// Package apps holds the per-application split tunneling list: entries are
// either an executable name ("Telegram.exe") or a full path to one.
package apps

import (
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type Mode string

const (
	ModeOff    Mode = "off"
	ModeOnly   Mode = "only"   // only these apps go through the VPN
	ModeExcept Mode = "except" // these apps bypass the VPN
)

// Normalize turns user input into an entry, or "" when it is not one.
// "telegram" -> "telegram.exe"; paths keep their folders.
func Normalize(raw string) string {
	s := strings.TrimSpace(strings.Trim(strings.TrimSpace(raw), `"'`))
	if s == "" || strings.ContainsAny(s, "*?<>|") {
		return ""
	}
	isPath := strings.ContainsAny(s, `\/`)
	if isPath {
		s = strings.ReplaceAll(s, "/", `\`)
		for strings.Contains(s, `\\`) {
			s = strings.ReplaceAll(s, `\\`, `\`)
		}
	}
	if !strings.EqualFold(filepath.Ext(strings.ReplaceAll(s, `\`, "/")), ".exe") {
		s += ".exe"
	}
	base := s
	if i := strings.LastIndex(s, `\`); i >= 0 {
		base = s[i+1:]
	}
	if base == ".exe" || base == "" {
		return ""
	}
	return s
}

// IsPath reports whether the entry names one executable by full path.
func IsPath(entry string) bool { return strings.Contains(entry, `\`) }

// Name is the executable name of an entry.
func Name(entry string) string {
	if i := strings.LastIndex(entry, `\`); i >= 0 {
		return entry[i+1:]
	}
	return entry
}

// Regex matches the process path of an entry, case-insensitively (Windows
// paths are case-insensitive, sing-box compares exactly otherwise).
func Regex(entry string) string {
	if IsPath(entry) {
		return `(?i)^` + regexp.QuoteMeta(entry) + `$`
	}
	return `(?i)(^|[\\/])` + regexp.QuoteMeta(entry) + `$`
}

func Regexes(list []string) []string {
	out := make([]string, 0, len(list))
	for _, e := range list {
		out = append(out, Regex(e))
	}
	return out
}

// Merge adds entries (normalized, case-insensitive dedupe) and returns the
// new list sorted by name and how many were added.
func Merge(list []string, add []string) ([]string, int) {
	seen := map[string]bool{}
	out := make([]string, 0, len(list)+len(add))
	for _, e := range list {
		if k := strings.ToLower(e); !seen[k] {
			seen[k] = true
			out = append(out, e)
		}
	}
	added := 0
	for _, raw := range add {
		e := Normalize(raw)
		if e == "" || seen[strings.ToLower(e)] {
			continue
		}
		seen[strings.ToLower(e)] = true
		out = append(out, e)
		added++
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(Name(out[i])) < strings.ToLower(Name(out[j]))
	})
	return out, added
}

func Remove(list []string, entry string) []string {
	out := list[:0:0]
	for _, e := range list {
		if !strings.EqualFold(e, entry) {
			out = append(out, e)
		}
	}
	return out
}
