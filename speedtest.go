package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"
)

// SpeedResult measures HTTP traffic through the active VPN's local proxy.
type SpeedResult struct {
	LatencyMS int64   `json:"latencyMs"`
	Download  float64 `json:"downloadMbps"`
	Upload    float64 `json:"uploadMbps"`
}

func measureSpeed(ctx context.Context, client *http.Client, base string, downBytes, upBytes int) (SpeedResult, error) {
	var result SpeedResult
	var samples []int64
	for i := 0; i < 4; i++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/__down?bytes=0", nil)
		if err != nil {
			return result, err
		}
		start := time.Now()
		resp, err := client.Do(req)
		if err != nil {
			return result, err
		}
		_, err = io.Copy(io.Discard, io.LimitReader(resp.Body, 1024))
		resp.Body.Close()
		if err != nil {
			return result, err
		}
		if resp.StatusCode != http.StatusOK {
			return result, fmt.Errorf("сервер теста: HTTP %d", resp.StatusCode)
		}
		if i > 0 {
			samples = append(samples, time.Since(start).Milliseconds())
		}
	}
	sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
	result.LatencyMS = samples[len(samples)/2]
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/__down?bytes=%d", base, downBytes), nil)
	if err != nil {
		return result, err
	}
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return result, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return result, fmt.Errorf("сервер теста: HTTP %d", resp.StatusCode)
	}
	n, err := io.Copy(io.Discard, io.LimitReader(resp.Body, int64(downBytes)+1))
	resp.Body.Close()
	if err != nil {
		return result, err
	}
	if n != int64(downBytes) {
		return result, errors.New("неполный ответ теста скорости")
	}
	result.Download = float64(n) * 8 / time.Since(start).Seconds() / 1e6
	req, err = http.NewRequestWithContext(ctx, http.MethodPost, base+"/__up", bytes.NewReader(make([]byte, upBytes)))
	if err != nil {
		return result, err
	}
	start = time.Now()
	resp, err = client.Do(req)
	if err != nil {
		return result, err
	}
	_, err = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	resp.Body.Close()
	if err != nil {
		return result, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return result, fmt.Errorf("сервер теста: HTTP %d", resp.StatusCode)
	}
	result.Upload = float64(upBytes) * 8 / time.Since(start).Seconds() / 1e6
	return result, nil
}

// RunSpeedTest never falls back to the physical network if the tunnel fails.
func (a *App) RunSpeedTest() (SpeedResult, error) {
	st := a.eng.Status()
	if !st.Running || st.Unknown || st.MixedPort <= 0 {
		return SpeedResult{}, errors.New("сначала подключите VPN")
	}
	a.speedMu.Lock()
	if a.speedStop != nil {
		a.speedMu.Unlock()
		return SpeedResult{}, errors.New("тест уже выполняется")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	a.speedStop = cancel
	a.speedMu.Unlock()
	defer func() { cancel(); a.speedMu.Lock(); a.speedStop = nil; a.speedMu.Unlock() }()
	transport := &http.Transport{Proxy: http.ProxyURL(st.proxy()), DisableKeepAlives: false}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return measureSpeed(ctx, client, "https://speed.cloudflare.com", 10000000, 2000000)
}

func (a *App) CancelSpeedTest() {
	a.speedMu.Lock()
	defer a.speedMu.Unlock()
	if a.speedStop != nil {
		a.speedStop()
	}
}
