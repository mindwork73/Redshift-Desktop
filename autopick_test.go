package main

import (
	"testing"
	"time"

	"redshift/internal/sub"
)

func TestAutoPickOrder(t *testing.T) {
	sel := sub.Server{ID: "auto", Protocol: sub.ProtoTrojan}
	t2 := sub.Server{ID: "t2", Protocol: sub.ProtoTrojan}
	t3 := sub.Server{ID: "t3", Protocol: sub.ProtoVLESSRealty}
	h := sub.Server{ID: "h", Protocol: sub.ProtoHysteria2}
	a1 := sub.Server{ID: "a1", Protocol: sub.ProtoAmneziaWG, PrivateKey: "K"}
	a2 := sub.Server{ID: "a2", Protocol: sub.ProtoAmneziaWG, PrivateKey: "K"}
	out := autoPickOrder(sel, []sub.Server{sel, t2, t3, h, a1, a2})
	var ids []string
	for _, s := range out {
		ids = append(ids, s.ID)
	}
	want := []string{"auto", "t2", "h", "t3", "a1"}
	if len(ids) != len(want) {
		t.Fatalf("got %v", ids)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("got %v want %v", ids, want)
		}
	}
}

func TestChoosePick(t *testing.T) {
	sel := sub.Server{ID: "sel"}
	a := sub.Server{ID: "a"}
	b := sub.Server{ID: "b"}
	// selected works: keep it even if slower
	s, ok := choosePick("sel", []pickResult{{a, 50 * time.Millisecond, true}, {sel, 900 * time.Millisecond, true}})
	if !ok || s.ID != "sel" {
		t.Fatalf("want sel, got %v", s.ID)
	}
	// selected dead: fastest of the rest
	s, ok = choosePick("sel", []pickResult{{sel, 0, false}, {a, 300 * time.Millisecond, true}, {b, 120 * time.Millisecond, true}})
	if !ok || s.ID != "b" {
		t.Fatalf("want b, got %v", s.ID)
	}
	if _, ok = choosePick("sel", []pickResult{{sel, 0, false}, {a, 0, false}}); ok {
		t.Fatal("nothing answered")
	}
}
