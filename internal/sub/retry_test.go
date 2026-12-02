package sub

import (
	"context"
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
