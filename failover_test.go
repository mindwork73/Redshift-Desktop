package main

import (
	"testing"

	"redshift/internal/sub"
)

func TestFailoverOrderingAndDedupe(t *testing.T) {
	tcp1 := sub.Server{ID: "t1", Protocol: sub.ProtoTrojan}
	tcp2 := sub.Server{ID: "t2", Protocol: sub.ProtoVLESSRealty}
	hy2 := sub.Server{ID: "h", Protocol: sub.ProtoHysteria2}
	awgB1 := sub.Server{ID: "a1", Protocol: sub.ProtoAmneziaWG, PrivateKey: "K"}
	awgB2 := sub.Server{ID: "a2", Protocol: sub.ProtoAmneziaWG, PrivateKey: "K"}
	if !udpBased(hy2) || !udpBased(awgB1) || udpBased(tcp1) {
		t.Fatal("transport classification")
	}
	out := dedupeAWGKeys([]sub.Server{awgB1, hy2, awgB2, tcp2})
	if len(out) != 3 || out[0].ID != "a1" || out[1].ID != "h" || out[2].ID != "t2" {
		t.Fatalf("dedupe: %+v", out)
	}
}
