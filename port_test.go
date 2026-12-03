package main

import (
	"net"
	"testing"

	"redshift/internal/singbox"
)

func TestPickMixedPort(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	busy := l.Addr().(*net.TCPAddr).Port
	if got := pickMixedPort(busy); got == busy || got == 0 {
		t.Fatalf("busy port %d: got %d", busy, got)
	}
	l.Close()
	if got := pickMixedPort(busy); got != busy {
		t.Fatalf("free port %d: got %d", busy, got)
	}
}

func TestStatusProxy(t *testing.T) {
	if got := (engineStatus{}).proxy().String(); got != "http://127.0.0.1:10809" || singbox.MixedPort != 10809 {
		t.Fatal(got)
	}
	if got := (engineStatus{MixedPort: 5000}).proxy().String(); got != "http://127.0.0.1:5000" {
		t.Fatal(got)
	}
}
