package singbox

import (
	"context"
	"encoding/json"
	"net"
	"strings"

	"redshift/internal/sub"
)

// BuildProbe returns a minimal config for checking a single server: no TUN,
// only a local mixed inbound on listenPort that routes everything to the
// server. It runs alongside the main core, so several servers can be tested
// while the active connection stays up.
func BuildProbe(s sub.Server, listenPort int, resolver func(context.Context, string) (string, error)) ([]byte, error) {
	if s.UsesTLS() && s.SNI == "" && net.ParseIP(s.Address) == nil {
		s.SNI = s.Address
	}
	if s.IsAmnezia() && strings.EqualFold(strings.TrimSpace(s.Address), "redpillcloud.ru") {
		s.Address = "nl.redpillcloud.ru"
	}
	s.Address = resolveEndpoint(s.Address, resolver)
	tag := "proxy"
	cfg := obj{
		"log": obj{"level": "error"},
		"dns": obj{
			"servers": []obj{{"tag": "local-dns", "type": "udp", "server": localDNS}},
			"final":   "local-dns",
		},
		"inbounds": []obj{
			{"type": "mixed", "tag": "probe-in", "listen": "127.0.0.1", "listen_port": listenPort},
		},
		"outbounds": []obj{{"type": "direct", "tag": "direct"}},
		"route":     obj{"final": tag, "default_domain_resolver": "local-dns"},
	}
	if s.IsAmnezia() {
		cfg["endpoints"] = []obj{amneziaEndpoint(tag, s)}
	} else {
		cfg["outbounds"] = append([]obj{outbound(tag, s)}, cfg["outbounds"].([]obj)...)
	}
	return json.Marshal(cfg)
}
