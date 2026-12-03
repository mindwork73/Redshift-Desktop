package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"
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
	setTempDir(t)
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

func TestDownloadResumesAfterDrop(t *testing.T) {
	payload := make([]byte, 3<<20)
	for i := range payload {
		payload[i] = byte(i * 7)
	}
	sum := sha256.Sum256(payload)
	var calls, ranged int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
			w.WriteHeader(http.StatusOK)
			w.Write(payload[:len(payload)/2])
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler) // connection dropped mid-way
		}
		if r.Header.Get("Range") != "" {
			ranged++
		}
		http.ServeContent(w, r, "x.exe", time.Time{}, bytes.NewReader(payload))
	}))
	defer srv.Close()
	setTempDir(t)
	t.Setenv("NO_PROXY", "*")
	a := &App{}
	info := UpdateInfo{Version: "9.9.7", URL: srv.URL, SHA256: hex.EncodeToString(sum[:]), Size: int64(len(payload))}
	if _, err := a.downloadInstaller(info, http.DefaultClient); err == nil {
		t.Fatal("first attempt should fail")
	}
	path, err := a.downloadInstaller(info, http.DefaultClient)
	if err != nil {
		t.Fatal(err)
	}
	if ranged != 1 {
		t.Fatalf("second attempt did not use Range (ranged=%d)", ranged)
	}
	if got, _ := os.ReadFile(path); !bytes.Equal(got, payload) {
		t.Fatal("payload mismatch")
	}
}

// setTempDir redirects os.TempDir on every platform (Windows reads TMP/TEMP).
func setTempDir(t *testing.T) {
	dir := t.TempDir()
	for _, k := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(k, dir)
	}
}
