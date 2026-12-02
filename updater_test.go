package main

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"0.1.3", "0.1.2", true}, {"0.1.2", "0.1.2", false}, {"0.1.10", "0.1.9", true},
		{"v0.2.0", "0.1.9", true}, {"0.1.2", "0.1.3", false}, {"1.0", "0.9.9", true},
	}
	for _, c := range cases {
		if got := newer(c.latest, c.current); got != c.want {
			t.Errorf("newer(%q,%q)=%v", c.latest, c.current, got)
		}
	}
}

func TestTrustedDownload(t *testing.T) {
	ok := []string{"https://www.redpillcloud.ru/app/RedShift-Setup-0.1.3.exe", "https://redpillcloud.ru/x.exe"}
	bad := []string{"http://www.redpillcloud.ru/x.exe", "https://evil.com/x.exe", "https://redpillcloud.ru.evil.com/x.exe", "https://notredpillcloud.ru/x.exe"}
	for _, u := range ok {
		if err := trustedDownload(u); err != nil {
			t.Errorf("%s rejected: %v", u, err)
		}
	}
	for _, u := range bad {
		if trustedDownload(u) == nil {
			t.Errorf("%s accepted", u)
		}
	}
}

func TestDownloadVerifiesHash(t *testing.T) {
	payload := []byte("fake installer payload")
	sum := sha256.Sum256(payload)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write(payload) }))
	defer srv.Close()
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("NO_PROXY", "*")
	a := &App{}
	path, err := a.downloadInstaller(UpdateInfo{Version: "9.9.9", URL: srv.URL, SHA256: hex.EncodeToString(sum[:])}, http.DefaultClient)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != string(payload) {
		t.Fatal("payload mismatch")
	}
	if _, err := a.downloadInstaller(UpdateInfo{Version: "9.9.8", URL: srv.URL, SHA256: "00" + hex.EncodeToString(sum[1:])}, http.DefaultClient); err == nil {
		t.Fatal("tampered hash accepted")
	}
}
