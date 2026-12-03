package sub

import (
	"bytes"
	"compress/flate"
	"compress/zlib"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var directSchemes = []string{"vpn://", "vless://", "vmess://", "trojan://", "ss://", "hy2://", "hysteria2://"}

func IsDirectLink(s string) bool {
	s = strings.TrimSpace(s)
	for _, p := range directSchemes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

func ParseBody(body string) []Server {
	trimmed := strings.TrimSpace(body)
	if strings.HasPrefix(trimmed, "[") {
		return parseJSONList(trimmed)
	}
	if servers := parseLines(trimmed); len(servers) > 0 {
		return servers
	}
	decoded, err := decodeBase64Loose(strings.Join(strings.Fields(trimmed), ""))
	if err != nil {
		return nil
	}
	text := strings.TrimSpace(string(decoded))
	if strings.HasPrefix(text, "[") {
		return parseJSONList(text)
	}
	return parseLines(text)
}

func parseLines(text string) []Server {
	var out []Server
	seen := map[string]bool{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		s, err := ParseLink(line, i)
		if err != nil {
			continue
		}
		if seen[s.ID] {
			continue
		}
		seen[s.ID] = true
		out = append(out, s)
	}
	return out
}

func parseJSONList(text string) []Server {
	var items []struct {
		Protocol    string `json:"protocol"`
		Remark      string `json:"remark"`
		Address     string `json:"address"`
		Port        int    `json:"port"`
		ID          string `json:"id"`
		Flow        string `json:"flow"`
		Encryption  string `json:"encryption"`
		Network     string `json:"network"`
		TLS         bool   `json:"tls"`
		SNI         string `json:"sni"`
		PublicKey   string `json:"publicKey"`
		ShortID     string `json:"shortId"`
		Fingerprint string `json:"fingerprint"`
	}
	if json.Unmarshal([]byte(text), &items) != nil {
		return nil
	}
	var out []Server
	for i, it := range items {
		proto := ProtoVLESS
		switch {
		case it.PublicKey != "":
			proto = ProtoVLESSRealty
		case it.TLS:
			proto = ProtoVLESSTLS
		}
		s := Server{
			Name: firstNonEmpty(it.Remark, fmt.Sprintf("Node %d", i+1)), Protocol: proto,
			Address: it.Address, Port: orInt(it.Port, 443), UUID: it.ID, Flow: it.Flow,
			Encryption: firstNonEmpty(it.Encryption, "none"), Network: firstNonEmpty(it.Network, "tcp"),
			TLS: it.TLS, SNI: it.SNI, PublicKey: it.PublicKey, ShortID: it.ShortID,
			Fingerprint: firstNonEmpty(it.Fingerprint, "chrome"),
		}
		s.ID = stableID(fmt.Sprintf("json|%s|%d|%s", s.Address, s.Port, s.UUID))
		out = append(out, withRegion(s))
	}
	return out
}

func ParseLink(link string, index int) (Server, error) {
	link = strings.TrimSpace(link)
	name := fragmentName(link)
	clean := stripFragment(link)
	var (
		s   Server
		err error
	)
	switch {
	case strings.HasPrefix(clean, "vless://"):
		s, err = parseVLESS(clean, name, index)
	case strings.HasPrefix(clean, "vmess://"):
		s, err = parseVMess(clean, name, index)
	case strings.HasPrefix(clean, "trojan://"):
		s, err = parseTrojan(clean, name, index)
	case strings.HasPrefix(clean, "ss://"):
		s, err = parseShadowsocks(clean, name, index)
	case strings.HasPrefix(clean, "hy2://"), strings.HasPrefix(clean, "hysteria2://"):
		s, err = parseHysteria2(clean, name, index)
	case strings.HasPrefix(clean, "vpn://"):
		s, err = parseAmneziaVPN(clean, name, index)
	default:
		return Server{}, errors.New("unsupported link")
	}
	if err != nil {
		return Server{}, err
	}
	if s.Address == "" {
		return Server{}, errors.New("link has no server address")
	}
	if s.ID == "" {
		s.ID = stableID(clean)
	}
	return withRegion(s), nil
}

type userHostQuery struct {
	user   string
	host   string
	port   int
	params url.Values
}

func splitUserHostQuery(rest string, defaultPort int) userHostQuery {
	user, hostPart, ok := strings.Cut(rest, "@")
	if !ok {
		hostPart, user = user, ""
	}
	addr, query, _ := strings.Cut(hostPart, "?")
	params, _ := url.ParseQuery(query)
	host, port := splitHostPort(strings.TrimSuffix(addr, "/"), defaultPort)
	if u, err := url.PathUnescape(user); err == nil {
		user = u
	}
	return userHostQuery{user: user, host: host, port: port, params: params}
}

func splitHostPort(addr string, defaultPort int) (string, int) {
	if strings.HasPrefix(addr, "[") {
		end := strings.Index(addr, "]")
		if end > 0 {
			host := addr[1:end]
			if p, err := strconv.Atoi(strings.TrimPrefix(addr[end+1:], ":")); err == nil {
				return host, p
			}
			return host, defaultPort
		}
	}
	i := strings.LastIndex(addr, ":")
	if i < 0 {
		return addr, defaultPort
	}
	p, err := strconv.Atoi(addr[i+1:])
	if err != nil {
		return addr[:i], defaultPort
	}
	return addr[:i], p
}

func parseVLESS(link, name string, index int) (Server, error) {
	q := splitUserHostQuery(strings.TrimPrefix(link, "vless://"), 443)
	security := q.params.Get("security")
	proto := ProtoVLESS
	switch security {
	case "reality":
		proto = ProtoVLESSRealty
	case "tls":
		proto = ProtoVLESSTLS
	}
	return Server{
		Name: firstNonEmpty(name, fmt.Sprintf("VLESS Node %d", index+1)), Protocol: proto,
		Address: q.host, Port: q.port, UUID: q.user, Flow: q.params.Get("flow"),
		Encryption: firstNonEmpty(q.params.Get("encryption"), "none"),
		Network:    firstNonEmpty(q.params.Get("type"), "tcp"),
		TLS:        security == "reality" || security == "tls",
		SNI:        q.params.Get("sni"), PublicKey: q.params.Get("pbk"), ShortID: q.params.Get("sid"),
		Fingerprint: firstNonEmpty(q.params.Get("fp"), "chrome"),
		Path:        q.params.Get("path"), Host: q.params.Get("host"),
		Extra: q.params.Get("extra"), ALPN: q.params.Get("alpn"),
	}, nil
}

func parseTrojan(link, name string, index int) (Server, error) {
	q := splitUserHostQuery(strings.TrimPrefix(link, "trojan://"), 443)
	return Server{
		Name: firstNonEmpty(name, fmt.Sprintf("Trojan Node %d", index+1)), Protocol: ProtoTrojan,
		Address: q.host, Port: q.port, Password: q.user, TLS: true,
		SNI: firstNonEmpty(q.params.Get("sni"), q.host), ALPN: q.params.Get("alpn"),
		Fingerprint: q.params.Get("fp"),
		Network:     firstNonEmpty(q.params.Get("type"), "tcp"),
		Path:        q.params.Get("path"), Host: q.params.Get("host"),
	}, nil
}

func parseHysteria2(link, name string, index int) (Server, error) {
	rest := strings.TrimPrefix(strings.TrimPrefix(link, "hysteria2://"), "hy2://")
	q := splitUserHostQuery(rest, 2443)
	extra := map[string]int{}
	for _, k := range []string{"up_mbps", "down_mbps"} {
		if v, err := strconv.Atoi(q.params.Get(k)); err == nil {
			extra[k] = v
		}
	}
	s := Server{
		Name: firstNonEmpty(name, fmt.Sprintf("HY2 Node %d", index+1)), Protocol: ProtoHysteria2,
		Address: q.host, Port: q.port, Password: q.user, TLS: true,
		SNI: firstNonEmpty(q.params.Get("sni"), q.host), ALPN: q.params.Get("alpn"),
	}
	if obfs := strings.ToLower(q.params.Get("obfs")); obfs != "" && obfs != "none" {
		if obfs != "salamander" {
			return Server{}, errors.New("unsupported hysteria2 obfs: " + obfs)
		}
		s.Obfs, s.ObfsPassword = obfs, q.params.Get("obfs-password")
	}
	if len(extra) > 0 {
		b, _ := json.Marshal(extra)
		s.Extra = string(b)
	}
	return s, nil
}

func parseVMess(link, name string, index int) (Server, error) {
	raw, err := decodeBase64Loose(strings.TrimPrefix(link, "vmess://"))
	if err != nil {
		return Server{}, err
	}
	var v struct {
		PS   string          `json:"ps"`
		Add  string          `json:"add"`
		Port json.RawMessage `json:"port"`
		ID   string          `json:"id"`
		Scy  string          `json:"scy"`
		Net  string          `json:"net"`
		TLS  string          `json:"tls"`
		SNI  string          `json:"sni"`
		Path string          `json:"path"`
		Host string          `json:"host"`
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return Server{}, err
	}
	port, _ := strconv.Atoi(strings.Trim(string(v.Port), `"`))
	return Server{
		Name: firstNonEmpty(name, v.PS, fmt.Sprintf("VMess Node %d", index+1)), Protocol: ProtoVMess,
		Address: v.Add, Port: orInt(port, 443), UUID: v.ID, Encryption: firstNonEmpty(v.Scy, "auto"),
		Network: firstNonEmpty(v.Net, "tcp"), TLS: v.TLS == "tls", SNI: v.SNI, Path: v.Path, Host: v.Host,
	}, nil
}

func parseShadowsocks(link, name string, index int) (Server, error) {
	rest := strings.TrimPrefix(link, "ss://")
	rest, _, _ = strings.Cut(rest, "?")
	var methodPass, hostPort string
	if at := strings.LastIndex(rest, "@"); at > 0 {
		userinfo := rest[:at]
		hostPort = rest[at+1:]
		if dec, err := decodeBase64Loose(userinfo); err == nil && strings.Contains(string(dec), ":") {
			methodPass = string(dec)
		} else if u, err := url.PathUnescape(userinfo); err == nil {
			methodPass = u
		}
	} else {
		dec, err := decodeBase64Loose(rest)
		if err != nil {
			return Server{}, err
		}
		d := string(dec)
		at := strings.LastIndex(d, "@")
		if at < 0 {
			return Server{}, errors.New("bad ss link")
		}
		methodPass, hostPort = d[:at], d[at+1:]
	}
	method, password, ok := strings.Cut(methodPass, ":")
	if !ok {
		return Server{}, errors.New("bad ss credentials")
	}
	host, port := splitHostPort(strings.TrimSuffix(hostPort, "/"), 443)
	return Server{
		Name: firstNonEmpty(name, fmt.Sprintf("SS Node %d", index+1)), Protocol: ProtoShadowsocks,
		Address: host, Port: port, Password: password, Encryption: method,
	}, nil
}

func parseAmneziaVPN(link, name string, index int) (Server, error) {
	payload := strings.TrimPrefix(link, "vpn://")
	if len(payload) > 1_500_000 {
		return Server{}, errors.New("vpn:// link too large")
	}
	raw, err := decodeBase64Loose(payload)
	if err != nil {
		return Server{}, err
	}
	jsonBytes, err := qUncompress(raw)
	if err != nil {
		return Server{}, err
	}
	var root struct {
		Description string `json:"description"`
		DNS1        string `json:"dns1"`
		HostName    string `json:"hostName"`
		Containers  []struct {
			AWG map[string]any `json:"awg"`
		} `json:"containers"`
	}
	if err := json.Unmarshal(jsonBytes, &root); err != nil {
		return Server{}, err
	}
	if len(root.Containers) == 0 || root.Containers[0].AWG == nil {
		return Server{}, errors.New("vpn:// link has no AmneziaWG container")
	}
	awg := root.Containers[0].AWG
	lastConfig, _ := awg["last_config"].(string)
	if lastConfig == "" {
		return Server{}, errors.New("vpn:// link has no last_config")
	}
	var cfg struct {
		HostName      string          `json:"hostName"`
		Port          json.RawMessage `json:"port"`
		ClientPrivKey string          `json:"client_priv_key"`
		ServerPubKey  string          `json:"server_pub_key"`
		PSK           string          `json:"psk_key"`
		ClientIP      string          `json:"client_ip"`
		MTU           json.RawMessage `json:"mtu"`
	}
	if err := json.Unmarshal([]byte(lastConfig), &cfg); err != nil {
		return Server{}, err
	}
	port, _ := strconv.Atoi(strings.Trim(string(cfg.Port), `"`))
	mtu, _ := strconv.Atoi(strings.Trim(string(cfg.MTU), `"`))
	clientIP, _, _ := strings.Cut(firstNonEmpty(cfg.ClientIP, "10.8.0.2"), "/")

	str := func(k string) string {
		switch v := awg[k].(type) {
		case string:
			return v
		case float64:
			return strconv.FormatInt(int64(v), 10)
		}
		return ""
	}
	params := &AWGParams{
		Jc: str("Jc"), Jmin: str("Jmin"), Jmax: str("Jmax"),
		S1: str("S1"), S2: str("S2"), S3: str("S3"), S4: str("S4"),
		H1: str("H1"), H2: str("H2"), H3: str("H3"), H4: str("H4"),
		I1: str("I1"), I2: str("I2"), I3: str("I3"), I4: str("I4"), I5: str("I5"),
	}
	return Server{
		ID:   stableID("awg|" + cfg.ClientPrivKey + "|" + firstNonEmpty(cfg.HostName, root.HostName)),
		Name: firstNonEmpty(name, root.Description, "AmneziaWG"), Protocol: ProtoAmneziaWG,
		Address: firstNonEmpty(cfg.HostName, root.HostName), Port: orInt(port, 38668),
		PrivateKey: cfg.ClientPrivKey, PresharedKey: cfg.PSK, ServerPublicKey: cfg.ServerPubKey,
		LocalAddress: clientIP + "/32", MTU: orInt(mtu, 1280), AWG: params,
		DNS: firstNonEmpty(root.DNS1, "1.1.1.1"),
	}, nil
}

func qUncompress(raw []byte) ([]byte, error) {
	if len(raw) < 5 {
		return nil, errors.New("payload too short")
	}
	size := binary.BigEndian.Uint32(raw[:4])
	if size == 0 || size > 1<<20 {
		return nil, errors.New("bad uncompressed size")
	}
	body := raw[4:]
	if r, err := zlib.NewReader(bytes.NewReader(body)); err == nil {
		out, err := io.ReadAll(io.LimitReader(r, int64(size)+1))
		if err == nil && uint32(len(out)) == size {
			return out, nil
		}
	}
	out, err := io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(body)), int64(size)+1))
	if err != nil {
		return nil, err
	}
	if uint32(len(out)) != size {
		return nil, errors.New("uncompressed size mismatch")
	}
	return out, nil
}

func decodeBase64Loose(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimRight(s, "=")
	if b, err := base64.RawStdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return base64.RawURLEncoding.DecodeString(s)
}

func fragmentName(link string) string {
	i := strings.LastIndex(link, "#")
	if i < 0 || strings.HasPrefix(link, "vpn://") {
		return ""
	}
	frag := link[i+1:]
	if dec, err := url.QueryUnescape(frag); err == nil {
		return strings.TrimSpace(dec)
	}
	return strings.TrimSpace(frag)
}

func stripFragment(link string) string {
	if strings.HasPrefix(link, "vpn://") {
		return link
	}
	if i := strings.LastIndex(link, "#"); i >= 0 {
		return link[:i]
	}
	return link
}

func stableID(seed string) string {
	h := sha1.Sum([]byte(seed))
	return hex.EncodeToString(h[:6])
}

var regionNames = []struct {
	code    string
	pattern *regexp.Regexp
}{
	{"NL", regexp.MustCompile(`(?i)\bNL\b|🇳🇱|нидерланд|netherlands|amsterdam`)},
	{"US", regexp.MustCompile(`(?i)\bUS\b|\bUSA\b|🇺🇸|сша|google ai`)},
	{"EU", regexp.MustCompile(`(?i)\bEU\b|🇪🇺|европ|europe`)},
	{"DE", regexp.MustCompile(`(?i)\bDE\b|🇩🇪|германи|frankfurt`)},
}

func DeriveRegion(name, address string) string {
	for _, r := range regionNames {
		if r.pattern.MatchString(name) {
			return r.code
		}
	}
	switch {
	case strings.Contains(address, "awg-nl"), strings.Contains(address, "hy2-nl"):
		return "NL"
	case strings.Contains(address, "awg-eu"), strings.Contains(address, "hy2-eu"):
		return "EU"
	}
	return ""
}

var regionFlags = map[string]string{
	"NL": "🇳🇱", "EU": "🇪🇺", "US": "🇺🇸", "DE": "🇩🇪", "RU": "🇷🇺", "UK": "🇬🇧",
}

func withRegion(s Server) Server {
	if s.Region == "" {
		s.Region = DeriveRegion(s.Name, s.Address)
	}
	if f, ok := regionFlags[s.Region]; ok {
		s.Flag = f
	} else if s.Flag == "" {
		s.Flag = "🌐"
	}
	return s
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func orInt(v, def int) int {
	if v > 0 {
		return v
	}
	return def
}
