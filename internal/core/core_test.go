package core

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"redshift/internal/singbox"
	"redshift/internal/sub"
)

func TestEmbeddedCoreAcceptsRealKey(t *testing.T) {
	path := os.Getenv("REAL_VPN_LINK_FILE")
	if path == "" {
		t.Skip("REAL_VPN_LINK_FILE not set")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s, err := sub.ParseLink(strings.TrimSpace(string(raw)), 0)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := singbox.Build(s, singbox.Options{Mode: singbox.RoutingRules, BypassRussia: true,
		Resolver: func(context.Context, string) (string, error) { return "203.0.113.10", nil }})
	if err != nil {
		t.Fatal(err)
	}
	if err := Check(cfg); err != nil {
		t.Fatalf("embedded core rejected config: %v", err)
	}
}

func TestCoreStartStopProxiesTraffic(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	defer target.Close()
	cfg := []byte(`{"log":{"level":"error"},
	  "inbounds":[{"type":"mixed","tag":"in","listen":"127.0.0.1","listen_port":18809}],
	  "outbounds":[{"type":"direct","tag":"direct"}]}`)
	var c Core
	for round := 0; round < 2; round++ {
		if err := c.Start(cfg); err != nil {
			t.Fatalf("round %d start: %v", round, err)
		}
		proxy, _ := url.Parse("http://127.0.0.1:18809")
		client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{Proxy: http.ProxyURL(proxy)}}
		resp, err := client.Get(target.URL)
		if err != nil {
			t.Fatalf("round %d request via core: %v", round, err)
		}
		resp.Body.Close()
		if resp.StatusCode != 204 {
			t.Fatalf("round %d status %d", round, resp.StatusCode)
		}
		if err := c.Stop(); err != nil {
			t.Fatalf("round %d stop: %v", round, err)
		}
		if c.Running() {
			t.Fatal("still running after stop")
		}
	}
}
