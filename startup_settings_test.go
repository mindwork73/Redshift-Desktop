package main

import (
	"testing"

	"redshift/internal/store"
)

func TestConnectAtStartupAlsoStartsTray(t *testing.T) {
	cases := []struct{ connect, start, want bool }{
		{true, false, true}, // VPN at boot must come with the tray icon
		{true, true, true},
		{false, true, true},
		{false, false, false},
	}
	for _, c := range cases {
		got := startupSettings(store.Settings{AutoConnect: c.connect, AutoStart: c.start})
		if got.AutoStart != c.want || got.AutoConnect != c.connect {
			t.Fatalf("connect=%v start=%v -> %+v", c.connect, c.start, got)
		}
	}
}
