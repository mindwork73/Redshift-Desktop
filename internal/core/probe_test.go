package core

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"redshift/internal/healthprobe"
	"redshift/internal/singbox"
	"redshift/internal/sub"
)

func TestProbeThroughLocalShadowsocks(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	defer target.Close()

	ssPort, _ := FreePort()
	server := []byte(fmt.Sprintf(`{"log":{"level":"error"},
	  "inbounds":[{"type":"shadowsocks","listen":"127.0.0.1","listen_port":%d,"method":"aes-128-gcm","password":"probe-test-pass"}],
	  "outbounds":[{"type":"direct"}]}`, ssPort))
	var srv Core
	if err := srv.Start(server); err != nil {
		t.Fatalf("server core: %v", err)
	}
	defer srv.Stop()

	good := sub.Server{Protocol: sub.ProtoShadowsocks, Address: "127.0.0.1", Port: ssPort, Encryption: "aes-128-gcm", Password: "probe-test-pass"}
	dead := good
	dead.Port, _ = FreePort()

	for name, s := range map[string]sub.Server{"good": good, "dead": dead} {
		port, _ := FreePort()
		cfg, err := singbox.BuildProbe(s, port, nil)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		d, err := Probe(ctx, cfg, port, target.URL, 4*time.Second)
		cancel()
		t.Logf("%s: %v err=%v", name, d, err)
		if name == "good" && err != nil {
			t.Fatalf("probe through working server failed: %v", err)
		}
		if name == "good" {
			port, _ = FreePort()
			cfg, err = singbox.BuildProbe(s, port, nil)
			if err != nil {
				t.Fatal(err)
			}
			bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "down", 503) }))
			ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
			_, err = ProbeTargets(ctx, cfg, port, []healthprobe.Target{{URL: bad.URL, Status: 204}, {URL: target.URL, Status: 204}}, 4*time.Second)
			cancel()
			bad.Close()
			if err != nil {
				t.Fatalf("healthy target through proxy should succeed: %v", err)
			}
		}
		if name == "dead" && err == nil {
			t.Fatal("probe through dead server succeeded")
		}
	}
}
