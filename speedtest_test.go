package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestMeasureSpeedUsesRealResponses(t *testing.T) {
	var uploaded int64
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/__down":
			n, _ := strconv.Atoi(r.URL.Query().Get("bytes"))
			_, _ = w.Write(make([]byte, n))
		case "/__up":
			uploaded, _ = io.Copy(io.Discard, r.Body)
		default:
			http.NotFound(w, r)
		}
	}))
	defer s.Close()
	result, err := measureSpeed(context.Background(), s.Client(), s.URL, 10000, 2000)
	if err != nil {
		t.Fatal(err)
	}
	if result.Download <= 0 || result.Upload <= 0 || uploaded != 2000 {
		t.Fatalf("result=%+v uploaded=%d", result, uploaded)
	}
}

func TestMeasureSpeedRejectsIncompleteDownload(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("x")) }))
	defer s.Close()
	if _, err := measureSpeed(context.Background(), s.Client(), s.URL, 100, 10); err == nil {
		t.Fatal("short download accepted")
	}
}

func TestSpeedTestRequiresActiveTunnel(t *testing.T) {
	a := NewApp()
	if _, err := a.RunSpeedTest(); err == nil {
		t.Fatal("speed test started while disconnected")
	}
}
