package main

import (
	"encoding/json"
	"errors"
	"os"
	"runtime"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// DiagnosticSummary is an allowlist: subscription URLs, keys, server names,
// IP addresses, raw configs and logs are deliberately not included.
type DiagnosticSummary struct {
	Version           string `json:"version"`
	Platform          string `json:"platform"`
	CreatedAt         string `json:"createdAt"`
	Connected         bool   `json:"connected"`
	ServiceResponding bool   `json:"serviceResponding"`
	SubscriptionCount int    `json:"subscriptionCount"`
	ServerCount       int    `json:"serverCount"`
	RoutingMode       string `json:"routingMode"`
	FailoverEnabled   bool   `json:"failoverEnabled"`
}

func (a *App) diagnosticSummary() (DiagnosticSummary, error) {
	if a.store == nil || a.eng == nil {
		return DiagnosticSummary{}, errors.New("приложение ещё запускается")
	}
	data := a.store.Snapshot()
	status := a.eng.Status()
	mode := "unknown"
	if data.Settings.Mode == "rule" || data.Settings.Mode == "global" {
		mode = data.Settings.Mode
	}
	summary := DiagnosticSummary{Version: Version, Platform: runtime.GOOS + "/" + runtime.GOARCH,
		CreatedAt: time.Now().UTC().Format(time.RFC3339), Connected: status.Running && !status.Unknown,
		ServiceResponding: !status.Unknown, RoutingMode: mode, FailoverEnabled: !data.Settings.DisableFailover}
	for _, source := range data.Sources {
		if !source.IsLink {
			summary.SubscriptionCount++
		}
		summary.ServerCount += len(source.Servers)
	}
	return summary, nil
}

// ExportDiagnostics saves a minimal report locally; it does not transmit it.
func (a *App) ExportDiagnostics() (string, error) {
	summary, err := a.diagnosticSummary()
	if err != nil {
		return "", err
	}
	path, err := wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
		Title: "Сохранить отчёт RedShift", DefaultFilename: "redshift-diagnostics.json",
		Filters: []wailsruntime.FileFilter{{DisplayName: "JSON", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	data, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return "", err
	}
	if err = os.WriteFile(path, append(data, '\n'), 0o600); err != nil {
		return "", err
	}
	return path, nil
}
