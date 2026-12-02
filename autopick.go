package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"redshift/internal/store"
	"redshift/internal/sub"
)

const (
	autoPickCandidates = 8
	autoPickParallel   = 6
	autoPickDeadline   = 14 * time.Second
)

// autoPickOrder puts the selected server first, then alternates between
// UDP- and TCP-based servers so both transports get probed even when the
// list is capped: providers that cut one of them are the reason for this.
func autoPickOrder(selected sub.Server, all []sub.Server) []sub.Server {
	var udp, tcp []sub.Server
	for _, s := range all {
		if s.ID == selected.ID {
			continue
		}
		if udpBased(s) {
			udp = append(udp, s)
		} else {
			tcp = append(tcp, s)
		}
	}
	out := []sub.Server{selected}
	for i := 0; i < len(udp) || i < len(tcp); i++ {
		if i < len(tcp) {
			out = append(out, tcp[i])
		}
		if i < len(udp) {
			out = append(out, udp[i])
		}
	}
	out = dedupeAWGKeys(out)
	if len(out) > autoPickCandidates {
		out = out[:autoPickCandidates]
	}
	return out
}

type pickResult struct {
	server  sub.Server
	latency time.Duration
	ok      bool
}

// choosePick returns the selected server if it answered, otherwise the
// fastest server that did; ok is false when nothing answered.
func choosePick(selectedID string, results []pickResult) (sub.Server, bool) {
	var best *pickResult
	for i := range results {
		r := &results[i]
		if !r.ok {
			continue
		}
		if r.server.ID == selectedID {
			return r.server, true
		}
		if best == nil || r.latency < best.latency {
			best = r
		}
	}
	if best == nil {
		return sub.Server{}, false
	}
	return best.server, true
}

// pickFirstServer runs on the first connect after a subscription was added
// (while the selection is still just the list's first entry). It probes the
// selected server together with a few others and keeps the selected one if
// it works; otherwise it switches to the fastest server that answered. That
// way a user whose provider cuts TCP (or UDP) lands on a working server in
// seconds instead of waiting for the health check to trigger failover.
func (a *App) pickFirstServer(selected sub.Server) sub.Server {
	d := a.store.Snapshot()
	if d.Settings.DisableFailover {
		return selected
	}
	candidates := autoPickOrder(selected, d.Servers())
	if len(candidates) < 2 {
		_ = a.store.Update(func(d *store.Data) { d.SelectionChecked = true })
		return selected
	}
	log.Printf("autopick: probing %d servers (selected %q)", len(candidates), selected.Name)
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "autopick-probing")
	}
	ctx, cancel := context.WithTimeout(context.Background(), autoPickDeadline)
	defer cancel()

	ch := make(chan pickResult, len(candidates))
	sem := make(chan struct{}, autoPickParallel)
	var wg sync.WaitGroup
	for _, s := range candidates {
		wg.Add(1)
		go func(s sub.Server) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				ch <- pickResult{server: s}
				return
			}
			defer func() { <-sem }()
			lat, err := a.probeServer(ctx, s)
			if err != nil {
				log.Printf("autopick: probe %q (%s): %v", s.Name, s.Protocol, err)
				ch <- pickResult{server: s}
				return
			}
			log.Printf("autopick: probe %q (%s): ok %d ms", s.Name, s.Protocol, lat.Milliseconds())
			ch <- pickResult{server: s, latency: lat, ok: true}
		}(s)
	}

	var results []pickResult
	for range candidates {
		r := <-ch
		results = append(results, r)
		if r.ok && r.server.ID == selected.ID {
			break // the user's server works: no need to wait for the rest
		}
	}
	cancel()
	go func() { wg.Wait(); close(ch) }()

	best, ok := choosePick(selected.ID, results)
	if !ok {
		log.Printf("autopick: nothing answered, keeping %q", selected.Name)
		return selected
	}
	if err := a.store.Update(func(d *store.Data) { d.SelectedID, d.SelectionChecked = best.ID, true }); err != nil {
		return selected
	}
	if best.ID != selected.ID {
		log.Printf("autopick: %q -> %q", selected.Name, best.Name)
		a.setNotice(fmt.Sprintf("Выбрали «%s» — он лучше всего работает в вашей сети", best.Name))
	} else {
		log.Printf("autopick: keeping %q", selected.Name)
	}
	return best
}
