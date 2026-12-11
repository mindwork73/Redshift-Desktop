package healthprobe

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFirstUsesIndependentSuccessfulTarget(t *testing.T) {
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "bad", 503) }))
	defer bad.Close()
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	defer good.Close()
	_, err := First(context.Background(), good.Client(), []Target{{bad.URL, 204}, {good.URL, 204}})
	if err != nil {
		t.Fatalf("one target is healthy: %v", err)
	}
}
func TestFirstRejectsUnexpectedStatuses(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	defer s.Close()
	if _, err := First(context.Background(), s.Client(), []Target{{s.URL, 204}}); err == nil {
		t.Fatal("wrong status accepted")
	}
}
func TestFirstRespectsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	_, err := First(ctx, http.DefaultClient, []Target{{"https://example.invalid", 204}})
	if err == nil || time.Since(start) > time.Second {
		t.Fatal("cancelled probe did not stop")
	}
}

func TestFirstRejectsRedirect(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/other", http.StatusFound)
	}))
	defer s.Close()
	if _, err := First(context.Background(), s.Client(), []Target{{s.URL, 200}}); err == nil {
		t.Fatal("redirect accepted as a healthy endpoint")
	}
}
