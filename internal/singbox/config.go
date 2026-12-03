package singbox

import (
	"context"
	"encoding/json"
	"net"
	"strconv"
	"strings"
	"time"

	"redshift/internal/apps"
	"redshift/internal/sites"
	"redshift/internal/sub"
)

const (
	// MixedPort is the preferred local proxy port; Options.MixedPort overrides
	// it when another program already listens there.
	MixedPort     = 10809
	tunAddressV4  = "172.19.0.1/30"
	tunMTU        = 1400
	defaultHY2Up  = 20
	defaultHY2Dwn = 100
	remoteDNS     = "8.8.8.8"
	localDNS      = "77.88.8.8"
)

var ruDomainSuffixes = []string{".ru", ".su", ".xn--p1ai", ".moscow", ".xn--80adxhks", ".yandex", ".ya.ru"}

var adDomainSuffixes = []string{
	".doubleclick.net", ".googlesyndication.com", ".googleadservices.com",
	".adservice.google.com", ".googletagmanager.com", ".adform.net",
	".adnxs.com", ".adsrvr.org", ".adroll.com", ".amazon-adsystem.com",
	".moatads.com", ".outbrain.com", ".taboola.com", ".pubmatic.com",
	".rubiconproject.com", ".criteo.com", ".casalemedia.com",
	".scorecardresearch.com", ".quantserve.com", ".openx.net",
	".crwdcntrl.net", ".bluekai.com", ".demdex.net", ".adsystem.com",
}

type RoutingMode string

const (
	RoutingRules  RoutingMode = "rule"
	RoutingGlobal RoutingMode = "global"
)

type Options struct {
	Mode         RoutingMode
	BypassRussia bool
	BlockAds     bool
	SiteMode     sites.Mode
	SiteDomains  []string
	SiteCIDRs    []string
	GeoIPRuPath  string
	LogLevel     string
	LogPath      string
	SelfPath     string
	MixedPort    int `json:"-"` // set by the core runner, 0 = default
	// DNSDirect sends every DNS query to the local resolver. Used only while
	// the server is down, so services hosted in Russia under foreign domains
	// (vk.com, yandex.com, …) still resolve and go direct via geoip-ru.
	DNSDirect bool
	// AppMode/Apps: per-application split tunneling (entries from the apps
	// package: executable names or full paths).
	AppMode  apps.Mode                                              `json:"appMode,omitempty"`
	Apps     []string                                               `json:"apps,omitempty"`
	Resolver func(ctx context.Context, host string) (string, error) `json:"-"`
}

type obj = map[string]any

func Build(s sub.Server, o Options) ([]byte, error) {
	if o.Mode == "" {
		o.Mode = RoutingRules
	}
	if o.LogLevel == "" {
		o.LogLevel = "warn"
	}
	if o.MixedPort == 0 {
		o.MixedPort = MixedPort
	}
	if s.UsesTLS() && s.SNI == "" && net.ParseIP(s.Address) == nil {
		s.SNI = s.Address
	}
	if s.IsAmnezia() && strings.EqualFold(strings.TrimSpace(s.Address), "redpillcloud.ru") {
		s.Address = "nl.redpillcloud.ru"
	}
	s.Address = resolveEndpoint(s.Address, o.Resolver)

	tag := "proxy"
	cfg := obj{
		"log": logBlock(o),
		"dns": obj{
			"servers": []obj{
				{"tag": "remote-dns", "type": "https", "server": remoteDNS, "server_port": 443, "detour": tag},
				{"tag": "local-dns", "type": "udp", "server": localDNS},
			},
			"rules":    dnsRules(o),
			"final":    dnsFinal(o),
			"strategy": "ipv4_only",
		},
		"inbounds": []obj{
			{
				"type": "tun", "tag": "tun-in",
				"interface_name": "RedShift",
				"address":        []string{tunAddressV4},
				"mtu":            tunMTU,
				"auto_route":     true,
				"strict_route":   true,
				"stack":          "mixed",
			},
			{"type": "mixed", "tag": "mixed-in", "listen": "127.0.0.1", "listen_port": o.MixedPort},
		},
		"outbounds": []obj{
			{"type": "direct", "tag": "direct"},
			{"type": "block", "tag": "block"},
		},
		"route": routeConfig(tag, o),
	}
	if s.IsAmnezia() {
		cfg["endpoints"] = []obj{amneziaEndpoint(tag, s)}
	} else {
		cfg["outbounds"] = append([]obj{outbound(tag, s)}, cfg["outbounds"].([]obj)...)
	}
	return json.MarshalIndent(cfg, "", "  ")
}

func logBlock(o Options) obj {
	l := obj{"level": o.LogLevel, "timestamp": true}
	if o.LogPath != "" {
		l["output"] = o.LogPath
	}
	return l
}

func resolveEndpoint(host string, resolver func(context.Context, string) (string, error)) string {
	if host == "" || net.ParseIP(host) != nil {
		return host
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if resolver != nil {
		if ip, err := resolver(ctx, host); err == nil && ip != "" {
			return ip
		}
		return host
	}
	addrs, err := net.DefaultResolver.LookupIP(ctx, "ip4", host)
	if err != nil || len(addrs) == 0 {
		return host
	}
	return addrs[0].String()
}

func (o Options) siteMode() sites.Mode {
	if len(o.SiteDomains) == 0 && len(o.SiteCIDRs) == 0 {
		return sites.ModeOff
	}
	switch o.SiteMode {
	case sites.ModeOnly, sites.ModeExcept:
		return o.SiteMode
	}
	return sites.ModeOff
}

func (o Options) appMode() apps.Mode {
	if len(o.Apps) == 0 {
		return apps.ModeOff
	}
	switch o.AppMode {
	case apps.ModeOnly, apps.ModeExcept:
		return o.AppMode
	}
	return apps.ModeOff
}

func (o Options) russiaDirect() bool {
	return o.Mode == RoutingRules && o.BypassRussia && o.siteMode() != sites.ModeOnly
}

func dnsFinal(o Options) string {
	if o.DNSDirect || o.siteMode() == sites.ModeOnly {
		return "local-dns"
	}
	return "remote-dns"
}

func dnsRules(o Options) []obj {
	rules := []obj{}
	if o.SelfPath != "" {
		rules = append(rules, obj{"process_path": []string{o.SelfPath}, "server": "local-dns"})
	}
	if o.DNSDirect {
		return rules // the server is down: everything resolves directly
	}
	switch o.siteMode() {
	case sites.ModeOnly:
		if len(o.SiteDomains) > 0 {
			rules = append(rules, obj{"domain_suffix": o.SiteDomains, "server": "remote-dns"})
		}
	case sites.ModeExcept:
		if len(o.SiteDomains) > 0 {
			rules = append(rules, obj{"domain_suffix": o.SiteDomains, "server": "local-dns"})
		}
	}
	if o.russiaDirect() {
		rules = append(rules, obj{"domain_suffix": ruDomainSuffixes, "server": "local-dns"})
	}
	return rules
}

func siteRuleSet(o Options) obj {
	var headless []obj
	if len(o.SiteDomains) > 0 {
		headless = append(headless, obj{"domain_suffix": o.SiteDomains})
	}
	if len(o.SiteCIDRs) > 0 {
		headless = append(headless, obj{"ip_cidr": o.SiteCIDRs})
	}
	return obj{"type": "inline", "tag": "user-sites", "rules": headless}
}

func routeConfig(tag string, o Options) obj {
	rules := []obj{
		{"inbound": []string{"mixed-in"}, "outbound": tag},
	}
	if o.SelfPath != "" {
		rules = append(rules, obj{"process_path": []string{o.SelfPath}, "outbound": "direct"})
	}
	rules = append(rules, []obj{
		{"action": "sniff"},
		{"protocol": "dns", "action": "hijack-dns"},
		{"ip_is_private": true, "outbound": "direct"},
	}...)
	if o.appMode() == apps.ModeExcept {
		rules = append(rules, obj{"process_path_regex": apps.Regexes(o.Apps), "outbound": "direct"})
	}
	rules = append(rules, obj{"network": []string{"udp"}, "port": []int{443}, "action": "reject"})
	if o.appMode() == apps.ModeOnly {
		rules = append(rules, obj{"process_path_regex": apps.Regexes(o.Apps), "outbound": tag})
	}
	ruleSets := []obj{}
	if o.BlockAds && o.Mode == RoutingRules {
		rules = append(rules, obj{"domain_suffix": adDomainSuffixes, "outbound": "block"})
	}
	final := tag
	if o.appMode() == apps.ModeOnly {
		final = "direct"
	}
	switch o.siteMode() {
	case sites.ModeOnly:
		rules = append(rules, obj{"rule_set": []string{"user-sites"}, "outbound": tag})
		ruleSets = append(ruleSets, siteRuleSet(o))
		final = "direct"
	case sites.ModeExcept:
		rules = append(rules, obj{"rule_set": []string{"user-sites"}, "outbound": "direct"})
		ruleSets = append(ruleSets, siteRuleSet(o))
	}
	if o.russiaDirect() {
		rules = append(rules, obj{"domain_suffix": ruDomainSuffixes, "outbound": "direct"})
		if o.GeoIPRuPath != "" {
			rules = append(rules, obj{"rule_set": []string{"geoip-ru"}, "outbound": "direct"})
			ruleSets = append(ruleSets, obj{"type": "local", "tag": "geoip-ru", "format": "binary", "path": o.GeoIPRuPath})
		}
	}
	r := obj{
		"rules":                   rules,
		"final":                   final,
		"auto_detect_interface":   true,
		"default_domain_resolver": "local-dns",
	}
	if o.SelfPath != "" || o.appMode() != apps.ModeOff {
		r["find_process"] = true
	}
	if len(ruleSets) > 0 {
		r["rule_set"] = ruleSets
	}
	return r
}

func splitList(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func tlsBlock(s sub.Server, defaultALPN []string) obj {
	t := obj{"enabled": true, "server_name": firstNonEmpty(s.SNI, s.Address)}
	if alpn := splitList(s.ALPN); len(alpn) > 0 {
		t["alpn"] = alpn
	} else if len(defaultALPN) > 0 {
		t["alpn"] = defaultALPN
	}
	if s.IsReality() {
		t["utls"] = obj{"enabled": true, "fingerprint": firstNonEmpty(s.Fingerprint, "chrome")}
		t["reality"] = obj{"enabled": true, "public_key": s.PublicKey, "short_id": s.ShortID}
	} else if s.Fingerprint != "" {
		t["utls"] = obj{"enabled": true, "fingerprint": s.Fingerprint}
	}
	return t
}

func parseExtra(extra string) map[string]any {
	if strings.TrimSpace(extra) == "" {
		return nil
	}
	var m map[string]any
	if json.Unmarshal([]byte(extra), &m) == nil {
		return m
	}
	return nil
}

func transport(s sub.Server) obj {
	network := s.Transport()
	switch network {
	case "ws", "xhttp", "httpupgrade":
	case "grpc":
		return obj{"type": "grpc", "service_name": strings.TrimPrefix(s.Path, "/")}
	default:
		return nil
	}
	t := obj{"type": network, "path": firstNonEmpty(s.Path, "/")}
	headers := map[string]string{}
	host := firstNonEmpty(s.Host, s.SNI)
	if extra := parseExtra(s.Extra); extra != nil {
		if h, ok := extra["headers"].(map[string]any); ok {
			for k, v := range h {
				if sv, ok := v.(string); ok {
					headers[k] = sv
				}
			}
		}
		if p, ok := extra["path"].(string); ok && p != "" {
			t["path"] = p
		}
		if network == "xhttp" {
			if mode, ok := extra["mode"].(string); ok && mode != "" {
				t["mode"] = mode
			}
		}
	}
	if network == "xhttp" {
		if host != "" {
			t["host"] = host
		}
	} else if host != "" {
		headers["Host"] = host
	}
	if len(headers) > 0 {
		t["headers"] = headers
	}
	return t
}

func outbound(tag string, s sub.Server) obj {
	base := obj{"tag": tag, "server": s.Address, "server_port": s.Port}
	switch s.Protocol {
	case sub.ProtoTrojan:
		base["type"] = "trojan"
		base["password"] = s.Password
		base["tls"] = tlsBlock(s, nil)
		if t := transport(s); t != nil {
			base["transport"] = t
		}
	case sub.ProtoHysteria2:
		base["type"] = "hysteria2"
		base["password"] = s.Password
		up, down := defaultHY2Up, defaultHY2Dwn
		if e := parseExtra(s.Extra); e != nil {
			if v, ok := e["up_mbps"].(float64); ok {
				up = int(v)
			}
			if v, ok := e["down_mbps"].(float64); ok {
				down = int(v)
			}
		}
		base["up_mbps"], base["down_mbps"] = up, down
		if s.Obfs != "" {
			base["obfs"] = obj{"type": s.Obfs, "password": s.ObfsPassword}
		}
		base["tls"] = tlsBlock(s, []string{"h3"})
	case sub.ProtoShadowsocks:
		base["type"] = "shadowsocks"
		base["method"] = firstNonEmpty(s.Encryption, "2022-blake3-aes-128-gcm")
		base["password"] = s.Password
	case sub.ProtoVMess:
		base["type"] = "vmess"
		base["uuid"] = s.UUID
		base["security"] = firstNonEmpty(s.Encryption, "auto")
		if s.TLS {
			base["tls"] = tlsBlock(s, nil)
		}
		if t := transport(s); t != nil {
			base["transport"] = t
		}
	default:
		base["type"] = "vless"
		base["uuid"] = s.UUID
		if s.Flow != "" {
			base["flow"] = s.Flow
		}
		if s.UsesTLS() {
			base["tls"] = tlsBlock(s, nil)
		}
		if t := transport(s); t != nil {
			base["transport"] = t
		}
	}
	return base
}

func amneziaEndpoint(tag string, s sub.Server) obj {
	peer := obj{
		"address":                       s.Address,
		"port":                          s.Port,
		"public_key":                    s.ServerPublicKey,
		"allowed_ips":                   []string{"0.0.0.0/0", "::/0"},
		"persistent_keepalive_interval": 25,
	}
	if s.PresharedKey != "" {
		peer["pre_shared_key"] = s.PresharedKey
	}
	ep := obj{
		"type":        "wireguard",
		"tag":         tag,
		"address":     []string{firstNonEmpty(s.LocalAddress, "10.8.0.2/32")},
		"private_key": s.PrivateKey,
		"peers":       []obj{peer},
	}
	if s.MTU > 0 {
		ep["mtu"] = s.MTU
	}
	if p := s.AWG; p != nil {
		for k, v := range map[string]string{"jc": p.Jc, "jmin": p.Jmin, "jmax": p.Jmax, "s1": p.S1, "s2": p.S2, "s3": p.S3, "s4": p.S4} {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				ep[k] = n
			}
		}
		for k, v := range map[string]string{"h1": p.H1, "h2": p.H2, "h3": p.H3, "h4": p.H4, "i1": p.I1, "i2": p.I2, "i3": p.I3, "i4": p.I4, "i5": p.I5} {
			if v = strings.TrimSpace(v); v != "" {
				ep[k] = v
			}
		}
	}
	return ep
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}
