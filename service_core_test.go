package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"redshift/internal/sub"
)

func newTestService(t *testing.T) (*vpnService, *httptest.Server) {
	t.Helper()
	dir := t.TempDir()
	v := &vpnService{runner: &coreRunner{dir: dir}, private: dir}
	srv := httptest.NewServer(v.handler())
	t.Cleanup(srv.Close)
	return v, srv
}

func post(t *testing.T, url string, body any) (int, string) {
	t.Helper()
	resp, err := http.Post(url, "application/json", bytes.NewReader(mustJSON(body)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var b bytes.Buffer
	_, _ = b.ReadFrom(resp.Body)
	return resp.StatusCode, b.String()
}

func TestServiceStatusAndStop(t *testing.T) {
	v, srv := newTestService(t)
	resp, err := http.Get(srv.URL + "/status")
	if err != nil {
		t.Fatal(err)
	}
	var st engineStatus
	_ = json.NewDecoder(resp.Body).Decode(&st)
	resp.Body.Close()
	if st.Running || st.Version != Version {
		t.Fatalf("status %+v", st)
	}
	v.state = svcState{Connected: true, Persist: true}
	if code, body := post(t, srv.URL+"/stop", struct{}{}); code != 200 {
		t.Fatalf("stop: %d %s", code, body)
	}
	raw, _ := os.ReadFile(v.statePath())
	if !strings.Contains(string(raw), `"connected":false`) {
		t.Fatalf("state not saved: %s", raw)
	}
}

func TestServiceUpdateOnlyRunsManifestInstaller(t *testing.T) {
	payload := []byte("signed-by-manifest installer")
	sum := sha256.Sum256(payload)
	sha := hex.EncodeToString(sum[:])
	const setupURL = "https://www.redpillcloud.ru/app/RedShift-Setup-9.9.9.exe"
	manifest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write(mustJSON(map[string]any{"windows": map[string]any{"version": "9.9.9", "url": setupURL, "sha256": sha}}))
	}))
	defer manifest.Close()
	old := updateURL
	updateURL = manifest.URL
	defer func() { updateURL = old }()
	t.Setenv("NO_PROXY", "*")

	var started string
	startInstallerHook = func(p string) error { started = p; return nil }
	defer func() { startInstallerHook = launchInstaller }()

	v, srv := newTestService(t)
	good := filepath.Join(t.TempDir(), "setup.exe")
	_ = os.WriteFile(good, payload, 0o644)
	evil := filepath.Join(t.TempDir(), "evil.exe")
	_ = os.WriteFile(evil, []byte("something else"), 0o644)

	refused := []updateRequest{
		{Version: "9.9.9", URL: "https://evil.example/x.exe", SHA256: sha, Path: good},           // untrusted host
		{Version: "9.9.9", URL: setupURL, SHA256: strings.Repeat("0", 64), Path: good},           // sha differs from manifest
		{Version: "9.9.8", URL: setupURL, SHA256: sha, Path: good},                               // version differs
		{Version: "9.9.9", URL: setupURL, SHA256: sha, Path: evil},                               // file content differs
		{Version: "9.9.9", URL: setupURL, SHA256: sha, Path: filepath.Join(t.TempDir(), "none")}, // missing
	}
	for i, r := range refused {
		if code, body := post(t, srv.URL+"/update", r); code == 200 {
			t.Fatalf("case %d accepted: %s", i, body)
		}
	}
	if started != "" {
		t.Fatal("installer started for a refused request")
	}
	if code, body := post(t, srv.URL+"/update", updateRequest{Version: "9.9.9", URL: setupURL, SHA256: sha, Path: good}); code != 200 {
		t.Fatalf("valid update refused: %d %s", code, body)
	}
	if !strings.HasPrefix(started, v.private) {
		t.Fatalf("installer not run from the private copy: %q", started)
	}
	if got, _ := os.ReadFile(started); !bytes.Equal(got, payload) {
		t.Fatal("private copy differs")
	}
}

func TestServiceForgetClearsBootReconnect(t *testing.T) {
	v, srv := newTestService(t)
	v.state = svcState{Connected: false, Persist: true, Request: &connectRequest{Persist: true}}
	if code, _ := post(t, srv.URL+"/forget", struct{}{}); code != 200 {
		t.Fatal("forget failed")
	}
	if v.state.Persist || v.state.Request.Persist {
		t.Fatalf("persist kept: %+v", v.state)
	}
}

// A stop from the window must cancel the reconnect attempts made at boot.
func TestServiceStopCancelsRestore(t *testing.T) {
	old := restorePause
	restorePause = 200 * time.Millisecond
	defer func() { restorePause = old }()
	v, srv := newTestService(t)
	// an unknown obfs makes the core refuse the config before any TUN exists
	bad := sub.Server{ID: "x", Protocol: sub.ProtoHysteria2, Address: "203.0.113.1", Port: 1, Obfs: "bogus"}
	v.state = svcState{Persist: true, Request: &connectRequest{Server: bad, Persist: true}}
	done := make(chan struct{})
	go func() { v.restore(v.userGen.Load()); close(done) }()
	time.Sleep(100 * time.Millisecond)
	if code, body := post(t, srv.URL+"/stop", struct{}{}); code != 200 {
		t.Fatalf("stop: %d %s", code, body)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second): // all 8 attempts would take over 7 s
		t.Fatal("restore kept trying after stop")
	}
}

func TestServiceRemovesOldInstallerCopies(t *testing.T) {
	v, _ := newTestService(t)
	old := filepath.Join(v.private, "RedShift-Setup-123.exe")
	_ = os.WriteFile(old, []byte("x"), 0o600)
	_ = os.WriteFile(v.statePath(), []byte("{}"), 0o600)
	v.removeInstallerCopies()
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("old installer kept")
	}
	if _, err := os.Stat(v.statePath()); err != nil {
		t.Fatal("state removed")
	}
}
