package main

import (
	"context"
	"log"
	"net/http"
	"redshift/internal/healthprobe"
	"time"
)

const (
	healthEvery   = 15 * time.Second
	healthTimeout = 8 * time.Second
	healthSlow    = 1500 * time.Millisecond
)

func (a *App) startHealth(serverID string) {
	a.mu.Lock()
	if a.healthStop != nil {
		a.healthStop()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.healthStop = cancel
	a.mu.Unlock()
	go a.healthLoop(ctx, serverID)
}

func (a *App) stopHealth() {
	a.mu.Lock()
	if a.healthStop != nil {
		a.healthStop()
		a.healthStop = nil
	}
	a.mu.Unlock()
}

func (a *App) healthLoop(ctx context.Context, serverID string) {
	failStreak := 0
	ticker := time.NewTicker(healthEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		st := a.eng.Status()
		if st.Unknown {
			// One missed answer must not end the checks (and failover with
			// them); the next tick asks again.
			log.Printf("health: service did not answer")
			continue
		} else if !st.Running {
			log.Printf("health: core is not running, checks stopped")
			a.emit()
			return
		}
		transport := &http.Transport{Proxy: http.ProxyURL(st.proxy()), DisableKeepAlives: true}
		client := &http.Client{Timeout: healthTimeout, Transport: transport}
		start := time.Now()
		probeCtx, cancel := context.WithTimeout(ctx, healthTimeout)
		latency, err := healthprobe.First(probeCtx, client, healthprobe.DefaultTargets)
		cancel()
		transport.CloseIdleConnections()
		ms := latency.Milliseconds()
		if err != nil {
			ms = time.Since(start).Milliseconds()
		}
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			failStreak++
			log.Printf("health: FAIL after %d ms (streak %d): %v", ms, failStreak, err)
			a.maybeFailover(serverID, failStreak)
			continue
		}
		if a.dnsDirectOn() {
			go a.leaveDNSDirect(serverID)
			return
		}
		if failStreak > 0 {
			log.Printf("health: recovered after %d failed checks, %d ms", failStreak, ms)
			failStreak = 0
		} else if time.Duration(ms)*time.Millisecond >= healthSlow {
			log.Printf("health: SLOW %d ms", ms)
		} else {
			log.Printf("health: ok %d ms", ms)
		}
	}
}
