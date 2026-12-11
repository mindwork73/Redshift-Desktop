package main

import (
	"encoding/json"
	"strings"
	"testing"

	"redshift/internal/store"
	"redshift/internal/sub"
)

func TestDiagnosticSummaryExcludesSubscriptionSecrets(t *testing.T) {
	s, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	const secret = "secret-example-token"
	if err := s.Update(func(d *store.Data) {
		d.Sources = []store.Source{{URL: "https://example.test/" + secret, Servers: []sub.Server{{Name: secret}}}}
		d.Settings.Mode = secret
	}); err != nil {
		t.Fatal(err)
	}
	a := NewApp()
	a.store = s
	report, err := a.diagnosticSummary()
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), secret) {
		t.Fatalf("report contains secret: %s", data)
	}
	if report.ServerCount != 1 || report.SubscriptionCount != 1 || report.RoutingMode != "unknown" {
		t.Fatalf("report: %+v", report)
	}
}
