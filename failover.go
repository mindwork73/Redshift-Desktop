package main

import (
	"context"
	"fmt"
	"log"
	"sort"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"redshift/internal/core"
	"redshift/internal/healthprobe"
	"redshift/internal/singbox"
	"redshift/internal/store"
	"redshift/internal/sub"
)

const (
	failoverAfter      = 2               // failed health checks in a row before switching
	failoverCooldown   = 2 * time.Minute // minimum time between two switches
	failoverCandidates = 8
	failoverParallel   = 4
	failoverProbeLimit = 8 * time.Second
)

type failoverState struct {
	mu      sync.Mutex
	running bool
	last    time.Time
	notice  string
}

// udpBased reports whether a server carries traffic over UDP. When a
// provider throttles one transport (often TCP to the bridges, sometimes
// UDP), a server of the other kind is the best bet.
func udpBased(s sub.Server) bool {
	return s.IsAmnezia() || s.Protocol == sub.ProtoHysteria2
}

type probeResult struct {
	server  sub.Server
	latency time.Duration
}

// maybeFailover is called by the health loop after consecutive failures.
func (a *App) maybeFailover(serverID string, streak int) {
	if streak < failoverAfter || a.store == nil || a.store.Snapshot().Settings.DisableFailover {
		return
	}
	a.fo.mu.Lock()
	if a.fo.running || time.Since(a.fo.last) < failoverCooldown {
		a.fo.mu.Unlock()
		return
	}
	a.fo.running = true
	a.fo.mu.Unlock()
	go func() {
		defer func() {
			a.fo.mu.Lock()
			a.fo.running = false
			a.fo.last = time.Now()
			a.fo.mu.Unlock()
		}()
		a.failover(serverID)
	}()
}

func (a *App) failover(currentID string) {
	d := a.store.Snapshot()
	current, ok := d.Find(currentID)
	if !ok {
		return
	}
	var other, same []sub.Server
	for _, s := range d.Servers() {
		if s.ID == currentID {
			continue
		}
		if udpBased(s) != udpBased(current) {
			other = append(other, s)
		} else {
			same = append(same, s)
		}
	}
	candidates := dedupeAWGKeys(append(other, same...))
	if len(candidates) > failoverCandidates {
		candidates = candidates[:failoverCandidates]
	}
	if len(candidates) == 0 {
		return
	}
	log.Printf("failover: %q not responding, probing %d servers", current.Name, len(candidates))
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "failover-probing", current.Name)
	}

	results := make(chan probeResult, len(candidates))
	sem := make(chan struct{}, failoverParallel)
	var wg sync.WaitGroup
	for _, s := range candidates {
		wg.Add(1)
		go func(s sub.Server) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			lat, err := a.probeServer(context.Background(), s)
			if err != nil {
				log.Printf("failover: probe %q (%s): %v", s.Name, s.Protocol, err)
				return
			}
			log.Printf("failover: probe %q (%s): ok %d ms", s.Name, s.Protocol, lat.Milliseconds())
			results <- probeResult{s, lat}
		}(s)
	}
	wg.Wait()
	close(results)
	var good []probeResult
	for r := range results {
		good = append(good, r)
	}
	if len(good) == 0 {
		log.Printf("failover: no working server found")
		a.setNotice(fmt.Sprintf("«%s» не отвечает, и ни один из проверенных серверов не ответил. Российские сайты пока работают напрямую", current.Name))
		a.enterDNSDirect(currentID)
		return
	}
	sort.Slice(good, func(i, j int) bool {
		oi, oj := udpBased(good[i].server) != udpBased(current), udpBased(good[j].server) != udpBased(current)
		if oi != oj {
			return oi
		}
		return good[i].latency < good[j].latency
	})
	best := good[0].server

	// The user may have disconnected or picked another server meanwhile.
	a.mu.Lock()
	stillActive := a.activeID == currentID
	a.mu.Unlock()
	if !stillActive || a.engineDown() {
		log.Printf("failover: connection changed while probing, not switching")
		return
	}
	log.Printf("failover: switching %q -> %q", current.Name, best.Name)
	a.setDNSDirect(false)
	if err := a.store.Update(func(d *store.Data) { d.SelectedID = best.ID }); err != nil {
		return
	}
	if _, err := a.Connect(); err != nil {
		return
	}
	a.setNotice(fmt.Sprintf("«%s» не отвечал — переключились на «%s»", current.Name, best.Name))
}

func (a *App) probeServer(parent context.Context, s sub.Server) (time.Duration, error) {
	port, err := core.FreePort()
	if err != nil {
		return 0, err
	}
	cfg, err := singbox.BuildProbe(s, port, nil)
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(parent, failoverProbeLimit+4*time.Second)
	defer cancel()
	return core.ProbeTargets(ctx, cfg, port, healthprobe.DefaultTargets, failoverProbeLimit)
}

func (a *App) setNotice(msg string) {
	a.fo.mu.Lock()
	a.fo.notice = msg
	a.fo.mu.Unlock()
	a.emit()
}

func (a *App) notice() string {
	a.fo.mu.Lock()
	defer a.fo.mu.Unlock()
	return a.fo.notice
}

// dedupeAWGKeys keeps one server per AmneziaWG private key: the same key is
// often imported once per bridge, and WireGuard accepts only one live
// endpoint per key, so probing both at once would make them fail each other.
func dedupeAWGKeys(in []sub.Server) []sub.Server {
	seen := map[string]bool{}
	var out []sub.Server
	for _, s := range in {
		if s.IsAmnezia() && s.PrivateKey != "" {
			if seen[s.PrivateKey] {
				continue
			}
			seen[s.PrivateKey] = true
		}
		out = append(out, s)
	}
	return out
}

func (a *App) clearNotice() {
	a.fo.mu.Lock()
	a.fo.notice = ""
	a.fo.mu.Unlock()
}

func (a *App) setDNSDirect(v bool) {
	a.mu.Lock()
	a.dnsDirect = v
	a.mu.Unlock()
}

func (a *App) dnsDirectOn() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.dnsDirect
}

// enterDNSDirect reconnects to the same (dead) server with DNS resolved
// directly; the health loop keeps probing and failover keeps searching.
func (a *App) enterDNSDirect(serverID string) {
	a.mu.Lock()
	ok := !a.dnsDirect && a.activeID == serverID
	if ok {
		a.dnsDirect = true
	}
	a.mu.Unlock()
	if !ok || a.engineDown() {
		return
	}
	log.Printf("dns: server down, resolving directly until it answers")
	notice := a.notice()
	_, _ = a.Connect()
	a.setNotice(notice)
}

// leaveDNSDirect restores normal DNS once the server answers again.
func (a *App) leaveDNSDirect(serverID string) {
	a.mu.Lock()
	ok := a.dnsDirect && a.activeID == serverID
	if ok {
		a.dnsDirect = false
	}
	a.mu.Unlock()
	if !ok || a.engineDown() {
		return
	}
	log.Printf("dns: server answers again, DNS back through the tunnel")
	a.clearNotice()
	_, _ = a.Connect()
}

// engineDown reports that the core is certainly stopped; a service that did
// not answer in time does not count.
func (a *App) engineDown() bool {
	st := a.eng.Status()
	return !st.Running && !st.Unknown
}
