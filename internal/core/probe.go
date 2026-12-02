package core

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common/json"
)

// FreePort asks the OS for an unused local TCP port.
func FreePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// Probe starts a throwaway core from a BuildProbe config, fetches target
// through its local proxy port and shuts the core down again. It returns the
// time the request took.
func Probe(ctx context.Context, config []byte, port int, target string, timeout time.Duration) (time.Duration, error) {
	base := baseContext()
	opts, err := json.UnmarshalExtendedContext[option.Options](base, config)
	if err != nil {
		return 0, fmt.Errorf("probe config: %w", err)
	}
	bctx, cancel := context.WithCancel(base)
	defer cancel()
	instance, err := box.New(box.Options{Context: bctx, Options: opts})
	if err != nil {
		return 0, err
	}
	defer instance.Close()
	if err := instance.Start(); err != nil {
		return 0, err
	}
	proxy, _ := url.Parse("http://127.0.0.1:" + strconv.Itoa(port))
	client := &http.Client{
		Timeout:   timeout,
		Transport: &http.Transport{Proxy: http.ProxyURL(proxy), DisableKeepAlives: true},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return 0, err
	}
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	resp.Body.Close()
	if resp.StatusCode >= 400 {
		return 0, errors.New("HTTP " + strconv.Itoa(resp.StatusCode))
	}
	return time.Since(start), nil
}
