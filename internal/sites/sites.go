package sites

import (
	"bytes"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/net/idna"
)

type Mode string

const (
	ModeOff    Mode = "off"
	ModeOnly   Mode = "only"
	ModeExcept Mode = "except"
)

type Entry struct {
	Hostname string   `json:"hostname"`
	IP       string   `json:"ip"`
	IPs      []string `json:"ips"`
}

var domainPattern = regexp.MustCompile(`^([a-z0-9_]([a-z0-9_-]{0,61}[a-z0-9_])?\.)+[a-z0-9-]{2,63}$`)

func Normalize(raw string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return "", errors.New("пустая строка")
	}
	if p, err := netip.ParsePrefix(s); err == nil {
		return p.Masked().String(), nil
	}
	if strings.Contains(s, "://") {
		if u, err := url.Parse(s); err == nil && u.Host != "" {
			s = u.Host
		}
	}
	s, _, _ = strings.Cut(s, "/")
	if host, _, err := net.SplitHostPort(s); err == nil {
		s = host
	}
	s = strings.TrimPrefix(strings.TrimPrefix(s, "*."), ".")
	s = strings.TrimSuffix(s, ".")
	if ip, err := netip.ParseAddr(s); err == nil {
		return netip.PrefixFrom(ip, ip.BitLen()).String(), nil
	}
	if ascii, err := idna.Lookup.ToASCII(s); err == nil {
		s = ascii
	}
	if !domainPattern.MatchString(s) {
		return "", errors.New("не похоже на сайт или IP: " + raw)
	}
	return s, nil
}

func IsCIDR(hostname string) bool {
	_, err := netip.ParsePrefix(hostname)
	return err == nil
}

func Parse(data []byte) ([]Entry, int, error) {
	trimmed := bytes.TrimSpace(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	var raw []Entry
	if bytes.HasPrefix(trimmed, []byte("[")) {
		var items []json.RawMessage
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return nil, 0, errors.New("файл не похож на список сайтов Amnezia: " + err.Error())
		}
		for _, it := range items {
			var e Entry
			if json.Unmarshal(it, &e) == nil && e.Hostname != "" {
				raw = append(raw, e)
				continue
			}
			var plain string
			if json.Unmarshal(it, &plain) == nil {
				raw = append(raw, Entry{Hostname: plain})
			}
		}
	} else {
		for _, line := range strings.Split(string(trimmed), "\n") {
			line, _, _ = strings.Cut(line, "#")
			for _, f := range strings.FieldsFunc(line, func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '\t' || r == '\r' }) {
				raw = append(raw, Entry{Hostname: f})
			}
		}
	}
	var out []Entry
	skipped := 0
	for _, e := range raw {
		h, err := Normalize(e.Hostname)
		if err != nil {
			skipped++
			continue
		}
		out = append(out, Entry{Hostname: h, IP: validIP(e.IP), IPs: validIPs(e.IPs)})
	}
	if len(out) == 0 {
		return nil, skipped, errors.New("в файле нет ни одного сайта или IP")
	}
	return Merge(nil, out), skipped, nil
}

func Export(entries []Entry) []byte {
	out := make([]Entry, len(entries))
	for i, e := range entries {
		out[i] = e
		if out[i].IPs == nil {
			out[i].IPs = []string{}
		}
	}
	data, _ := json.MarshalIndent(out, "", "    ")
	return data
}

func Merge(base, add []Entry) []Entry {
	index := map[string]int{}
	out := make([]Entry, 0, len(base)+len(add))
	for _, list := range [][]Entry{base, add} {
		for _, e := range list {
			if i, ok := index[e.Hostname]; ok {
				if e.IP != "" {
					out[i].IP = e.IP
				}
				if len(e.IPs) > 0 {
					out[i].IPs = e.IPs
				}
				continue
			}
			index[e.Hostname] = len(out)
			out = append(out, e)
		}
	}
	return out
}

func Remove(list []Entry, hostnames []string) []Entry {
	drop := map[string]bool{}
	for _, h := range hostnames {
		drop[h] = true
	}
	out := list[:0:0]
	for _, e := range list {
		if !drop[e.Hostname] {
			out = append(out, e)
		}
	}
	return out
}

func Split(entries []Entry) (domains, cidrs []string) {
	seen := map[string]bool{}
	addCIDR := func(c string) {
		if c != "" && !seen[c] {
			seen[c] = true
			cidrs = append(cidrs, c)
		}
	}
	for _, e := range entries {
		if IsCIDR(e.Hostname) {
			addCIDR(e.Hostname)
			continue
		}
		domains = append(domains, e.Hostname)
		for _, ip := range append([]string{e.IP}, e.IPs...) {
			if a, err := netip.ParseAddr(ip); err == nil {
				addCIDR(netip.PrefixFrom(a, a.BitLen()).String())
			}
		}
	}
	return domains, cidrs
}

func validIP(s string) string {
	if a, err := netip.ParseAddr(strings.TrimSpace(s)); err == nil {
		return a.String()
	}
	return ""
}

func validIPs(in []string) []string {
	var out []string
	for _, s := range in {
		if v := validIP(s); v != "" {
			out = append(out, v)
		}
	}
	return out
}
