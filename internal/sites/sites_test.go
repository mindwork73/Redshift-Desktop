package sites

import (
	"encoding/json"
	"os"
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"YouTube.com":                   "youtube.com",
		"https://www.instagram.com/x/y": "www.instagram.com",
		"*.googlevideo.com":             "googlevideo.com",
		"example.org:8443":              "example.org",
		"1.2.3.4":                       "1.2.3.4/32",
		"10.1.2.3/8":                    "10.0.0.0/8",
		"212.0.222.17/32":               "212.0.222.17/32",
		"2001:db8::1":                   "2001:db8::1/128",
		"сайт.рф":                       "xn--80aswg.xn--p1ai",
		"not a site":                    "",
	}
	for in, want := range cases {
		got, err := Normalize(in)
		if want == "" {
			if err == nil {
				t.Errorf("%q: want error, got %q", in, got)
			}
			continue
		}
		if err != nil || got != want {
			t.Errorf("%q: want %q, got %q (%v)", in, want, got, err)
		}
	}
}

func TestParsePlainTextAndMerge(t *testing.T) {
	entries, skipped, err := Parse([]byte("youtube.com\n# comment\ninstagram.com, 1.1.1.1\nyoutube.com\n???\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 || skipped != 1 {
		t.Fatalf("got %d entries, %d skipped: %+v", len(entries), skipped, entries)
	}
	merged := Merge(entries, []Entry{{Hostname: "youtube.com", IP: "142.250.1.1"}, {Hostname: "vk.com"}})
	if len(merged) != 4 || merged[0].IP != "142.250.1.1" {
		t.Fatalf("merge: %+v", merged)
	}
	if left := Remove(merged, []string{"vk.com", "1.1.1.1/32"}); len(left) != 2 {
		t.Fatalf("remove: %+v", left)
	}
}

func TestSplitAddsResolvedIPs(t *testing.T) {
	domains, cidrs := Split([]Entry{
		{Hostname: "twitch.tv", IP: "151.101.2.167", IPs: []string{"151.101.2.167", "151.101.66.167"}},
		{Hostname: "1.0.0.0/8"},
	})
	if len(domains) != 1 || len(cidrs) != 3 {
		t.Fatalf("domains=%v cidrs=%v", domains, cidrs)
	}
}

func TestExportIsAmneziaFormat(t *testing.T) {
	data := Export([]Entry{{Hostname: "twitch.tv", IP: "151.101.2.167"}, {Hostname: "1.0.0.0/8"}})
	var back []map[string]any
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	for _, e := range back {
		for _, k := range []string{"hostname", "ip", "ips"} {
			if _, ok := e[k]; !ok {
				t.Fatalf("export entry missing %q: %s", k, data)
			}
		}
	}
}

func TestRealAmneziaExportRoundTrip(t *testing.T) {
	path := os.Getenv("AMNEZIA_SITES_FILE")
	if path == "" {
		t.Skip("AMNEZIA_SITES_FILE not set")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	entries, skipped, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	domains, cidrs := Split(entries)
	t.Logf("entries=%d skipped=%d domains=%d cidrs=%d", len(entries), skipped, len(domains), len(cidrs))
	again, _, err := Parse(Export(entries))
	if err != nil || len(again) != len(entries) {
		t.Fatalf("round trip: %d vs %d (%v)", len(again), len(entries), err)
	}
}
