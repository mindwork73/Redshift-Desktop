package singbox

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"redshift/internal/apps"
	"redshift/internal/sites"
	"redshift/internal/sub"
)

func fakeAmneziaLink(t *testing.T) string {
	t.Helper()
	last, _ := json.Marshal(map[string]any{
		"hostName": "203.0.113.10", "port": 47668,
		"client_priv_key": "YNXtAzepDqRv9H52osJVDQnznT5AL11eVK3Es7qZlXE=",
		"server_pub_key":  "Z1XXLsKYkYxuiYjJIkRvtIKFepCYHTgON+GwPq7SOV4=",
		"psk_key":         "", "client_ip": "10.9.0.7", "mtu": "1280",
	})
	root, _ := json.Marshal(map[string]any{
		"description": "RedPill US", "dns1": "1.1.1.1", "hostName": "203.0.113.10",
		"containers": []any{map[string]any{"container": "amnezia-awg", "awg": map[string]any{
			"Jc": "4", "Jmin": "10", "Jmax": "50", "S1": "20", "S2": "30",
			"H1": "1020325451", "H2": "3288052141", "H3": "1766607858", "H4": "2528465083",
			"I1": "<b 0xc00000000108>", "last_config": string(last),
		}}},
	})
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.BigEndian, uint32(len(root)))
	w := zlib.NewWriter(&buf)
	_, _ = w.Write(root)
	_ = w.Close()
	return "vpn://" + base64.RawURLEncoding.EncodeToString(buf.Bytes())
}

const sampleSubscription = `vless://11111111-2222-3333-4444-555555555555@203.0.113.10:443?security=reality&sni=vk.com&pbk=Z1XXLsKYkYxuiYjJIkRvtIKFepCYHTgON-GwPq7SOV4&sid=ab12&fp=chrome&type=tcp&flow=xtls-rprx-vision#NL%20%E2%80%A2%20REALITY%20(%D0%BC%D0%BE%D1%81%D1%82%201)
vless://11111111-2222-3333-4444-555555555555@203.0.113.10:443?security=reality&sni=ya.ru&pbk=Z1XXLsKYkYxuiYjJIkRvtIKFepCYHTgON-GwPq7SOV4&sid=ab12&fp=chrome&type=xhttp&path=%2Fxh&mode=auto#NL%20%E2%80%A2%20XHTTP%20(%D0%BC%D0%BE%D1%81%D1%82%201)
trojan://secret-pass@203.0.113.10:39443?sni=redpillcloud.ru#%F0%9F%87%B3%F0%9F%87%B1%20NL%20Trojan
hy2://hy-pass@203.0.113.10:52443?sni=hy2-nl.redpillcloud.ru&insecure=0#NL%20%D0%A2%D1%83%D1%80%D0%B1%D0%BE%20(%D0%BC%D0%BE%D1%81%D1%82%201)
hysteria2://hy-pass@203.0.113.10:54443?sni=hy2-eu.redpillcloud.ru#EU%20%D0%A2%D1%83%D1%80%D0%B1%D0%BE
ss://YWVzLTEyOC1nY206YWJjZGVmZ2hpamtsbW5vcA@1.2.3.4:8388#SS
`

func singBoxBinary(t *testing.T) string {
	if p := os.Getenv("SINGBOX_BIN"); p != "" {
		return p
	}
	t.Skip("SINGBOX_BIN not set")
	return ""
}

func check(t *testing.T, name string, cfg []byte) {
	t.Helper()
	bin := singBoxBinary(t)
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, cfg, 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(bin, "check", "-c", path).CombinedOutput()
	if err != nil {
		t.Fatalf("%s: sing-box check failed: %s\n%s", name, out, cfg)
	}
}

func noResolve(_ context.Context, host string) (string, error) { return "203.0.113.10", nil }

func TestSubscriptionParsesAllProtocols(t *testing.T) {
	servers := sub.ParseBody(sampleSubscription)
	if len(servers) != 6 {
		t.Fatalf("want 6 servers, got %d", len(servers))
	}
	want := []sub.Protocol{sub.ProtoVLESSRealty, sub.ProtoVLESSRealty, sub.ProtoTrojan, sub.ProtoHysteria2, sub.ProtoHysteria2, sub.ProtoShadowsocks}
	for i, s := range servers {
		if s.Protocol != want[i] {
			t.Errorf("server %d: want %s, got %s", i, want[i], s.Protocol)
		}
	}
	if servers[0].Region != "NL" || servers[4].Region != "EU" {
		t.Errorf("regions: %q %q", servers[0].Region, servers[4].Region)
	}
	if servers[1].Network != "xhttp" || servers[1].Path != "/xh" {
		t.Errorf("xhttp parse: %+v", servers[1])
	}
	if servers[5].Encryption != "aes-128-gcm" || servers[5].Password != "abcdefghijklmnop" {
		t.Errorf("ss parse: %+v", servers[5])
	}
	encoded := base64.StdEncoding.EncodeToString([]byte(sampleSubscription))
	if n := len(sub.ParseBody(encoded)); n != 6 {
		t.Fatalf("base64 subscription: want 6, got %d", n)
	}
}

func TestAmneziaLinkParses(t *testing.T) {
	s, err := sub.ParseLink(fakeAmneziaLink(t), 0)
	if err != nil {
		t.Fatal(err)
	}
	if s.Protocol != sub.ProtoAmneziaWG || s.Address != "203.0.113.10" || s.Port != 47668 {
		t.Fatalf("bad awg: %+v", s)
	}
	if s.LocalAddress != "10.9.0.7/32" || s.AWG.Jc != "4" || s.AWG.I1 == "" || s.Region != "US" {
		t.Fatalf("bad awg fields: %+v %+v", s, s.AWG)
	}
}

func TestGeneratedConfigsPassSingBoxCheck(t *testing.T) {
	servers := sub.ParseBody(sampleSubscription)
	awg, err := sub.ParseLink(fakeAmneziaLink(t), 0)
	if err != nil {
		t.Fatal(err)
	}
	servers = append(servers, awg)
	modes := []Options{
		{Mode: RoutingRules, BypassRussia: true, BlockAds: true, Resolver: noResolve},
		{Mode: RoutingGlobal, SelfPath: `C:\Program Files\RedShift\RedShift.exe`, Resolver: noResolve},
		{Mode: RoutingRules, SiteMode: sites.ModeOnly, SiteDomains: []string{"youtube.com", "googlevideo.com"}, SiteCIDRs: []string{"1.0.0.0/8"}, Resolver: noResolve},
		{Mode: RoutingRules, BypassRussia: true, SiteMode: sites.ModeExcept, SiteDomains: []string{"twitch.tv"}, Resolver: noResolve},
	}
	for _, s := range servers {
		for i, o := range modes {
			cfg, err := Build(s, o)
			if err != nil {
				t.Fatal(err)
			}
			check(t, s.Name+"/"+string(rune('0'+i)), cfg)
		}
	}
}

func TestRealOwnerKey(t *testing.T) {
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
		t.Fatalf("real vpn:// link failed to parse: %v", err)
	}
	if s.PrivateKey == "" || s.ServerPublicKey == "" || s.AWG == nil || s.AWG.Jc == "" {
		t.Fatal("real link: missing key material or AWG params")
	}
	t.Logf("real link: proto=%s endpoint=%s:%d region=%s mtu=%d i1=%t name=%q",
		s.Protocol, s.Address, s.Port, s.Region, s.MTU, s.AWG.I1 != "", s.Name)
	cfg, err := Build(s, Options{Mode: RoutingRules, BypassRussia: true})
	if err != nil {
		t.Fatal(err)
	}
	check(t, "real", cfg)
}

func routeOf(t *testing.T, cfg []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(cfg, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestSiteModesWithAmneziaExport(t *testing.T) {
	path := os.Getenv("AMNEZIA_SITES_FILE")
	if path == "" {
		t.Skip("AMNEZIA_SITES_FILE not set")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	entries, _, err := sites.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	domains, cidrs := sites.Split(entries)
	server := sub.ParseBody(sampleSubscription)[1]
	for _, mode := range []sites.Mode{sites.ModeOnly, sites.ModeExcept} {
		cfg, err := Build(server, Options{Mode: RoutingRules, BypassRussia: true, BlockAds: true,
			SiteMode: mode, SiteDomains: domains, SiteCIDRs: cidrs, Resolver: noResolve})
		if err != nil {
			t.Fatal(err)
		}
		check(t, string(mode), cfg)
		m := routeOf(t, cfg)
		route := m["route"].(map[string]any)
		dns := m["dns"].(map[string]any)
		wantFinal, wantDNS := "proxy", "remote-dns"
		if mode == sites.ModeOnly {
			wantFinal, wantDNS = "direct", "local-dns"
		}
		if route["final"] != wantFinal || dns["final"] != wantDNS {
			t.Fatalf("%s: route.final=%v dns.final=%v", mode, route["final"], dns["final"])
		}
		t.Logf("%s: %d bytes config, final=%v", mode, len(cfg), route["final"])
	}
}

func TestQUICIsRejected(t *testing.T) {
	s := sub.ParseBody(sampleSubscription)[0]
	cfg, err := Build(s, Options{Mode: RoutingRules, BypassRussia: true, Resolver: noResolve})
	if err != nil {
		t.Fatal(err)
	}
	m := routeOf(t, cfg)
	rules := m["route"].(map[string]any)["rules"].([]any)
	quicAt, finalAt := -1, len(rules)
	for i, r := range rules {
		rule := r.(map[string]any)
		if rule["action"] == "reject" && rule["network"] != nil {
			quicAt = i
		}
		if rule["rule_set"] != nil && quicAt < 0 {
			finalAt = i
		}
	}
	if quicAt < 0 || quicAt > finalAt {
		t.Fatalf("QUIC reject rule missing or after routing rules: %v", rules)
	}
	check(t, "quic", cfg)
}

func TestDNSDirectWhileServerDown(t *testing.T) {
	s := sub.ParseBody(sampleSubscription)[0]
	for _, direct := range []bool{false, true} {
		cfg, err := Build(s, Options{Mode: RoutingRules, BypassRussia: true, SelfPath: `C:\RedShift.exe`, DNSDirect: direct, Resolver: noResolve})
		if err != nil {
			t.Fatal(err)
		}
		dns := routeOf(t, cfg)["dns"].(map[string]any)
		want := "remote-dns"
		if direct {
			want = "local-dns"
		}
		if dns["final"] != want {
			t.Fatalf("direct=%v final=%v", direct, dns["final"])
		}
		if strings.Contains(mustJSON(dns["rules"]), "remote-dns") == direct && direct {
			t.Fatalf("direct mode still routes DNS through the server: %v", dns["rules"])
		}
		check(t, "dnsdirect", cfg)
	}
}

func mustJSON(v any) string { b, _ := json.Marshal(v); return string(b) }

func TestAppSplitTunneling(t *testing.T) {
	s := sub.ParseBody(sampleSubscription)[0]
	list := []string{"Telegram.exe", `C:\Games\game.exe`}
	for _, mode := range []apps.Mode{apps.ModeExcept, apps.ModeOnly} {
		cfg, err := Build(s, Options{Mode: RoutingRules, BypassRussia: true, AppMode: mode, Apps: list, Resolver: noResolve})
		if err != nil {
			t.Fatal(err)
		}
		route := routeOf(t, cfg)["route"].(map[string]any)
		if route["find_process"] != true {
			t.Fatalf("%s: find_process off", mode)
		}
		var appRule map[string]any
		for _, r := range route["rules"].([]any) {
			if m := r.(map[string]any); m["process_path_regex"] != nil {
				appRule = m
			}
		}
		if appRule == nil {
			t.Fatalf("%s: no app rule", mode)
		}
		wantOut, wantFinal := "direct", "proxy"
		if mode == apps.ModeOnly {
			wantOut, wantFinal = "proxy", "direct"
		}
		if appRule["outbound"] != wantOut || route["final"] != wantFinal {
			t.Fatalf("%s: rule→%v final=%v", mode, appRule["outbound"], route["final"])
		}
		check(t, "apps-"+string(mode), cfg)
	}
}

func TestHysteria2Salamander(t *testing.T) {
	s, err := sub.ParseLink("hy2://user:pass@203.0.113.10:53444?sni=example.com&alpn=h3&obfs=salamander&obfs-password=p%2Bw#x", 0)
	if err != nil {
		t.Fatal(err)
	}
	if s.Obfs != "salamander" || s.ObfsPassword != "p+w" || s.Password != "user:pass" {
		t.Fatalf("parse: %+v", s)
	}
	cfg, err := Build(s, Options{Resolver: noResolve})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cfg), `"obfs"`) || strings.Contains(string(cfg), "clash_api") {
		t.Fatalf("config: %s", cfg)
	}
	if _, err := sub.ParseLink("hy2://u@203.0.113.10:1?obfs=other", 0); err == nil {
		t.Fatal("unknown obfs accepted")
	}
	check(t, "salamander", cfg)
}
