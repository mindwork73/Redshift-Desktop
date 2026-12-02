package sub

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestFetchSurvivesDroppedConnections(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if atomic.AddInt32(&calls, 1) <= 2 {
			conn, _, _ := w.(http.Hijacker).Hijack()
			conn.Close()
			return
		}
		w.Header().Set("subscription-userinfo", "upload=1; download=2; total=0; expire=1999999999")
		w.Write([]byte("trojan://pw@1.2.3.4:443?sni=a.ru#NL"))
	}))
	defer srv.Close()
	res, err := NewClient("test").Fetch(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("fetch failed after retries: %v", err)
	}
	if len(res.Servers) != 1 || res.Profile == nil || res.Profile.Expiry != 1999999999 || calls != 3 {
		t.Fatalf("servers=%d profile=%+v calls=%d", len(res.Servers), res.Profile, calls)
	}
}

type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("TLS handshake timeout")
}

func TestDirectThenViaFallsBackToTunnel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) }))
	defer srv.Close()
	direct := &http.Client{Transport: failingTransport{}}
	body, _, status, err := GetDirectThenVia(context.Background(), direct, func() *http.Client { return http.DefaultClient }, srv.URL, "t")
	if err != nil || status != 200 || string(body) != "ok" {
		t.Fatalf("fallback: body=%q status=%d err=%v", body, status, err)
	}
	if _, _, _, err := GetDirectThenVia(context.Background(), direct, func() *http.Client { return nil }, srv.URL, "t"); err == nil {
		t.Fatal("expected error without tunnel")
	}
}
