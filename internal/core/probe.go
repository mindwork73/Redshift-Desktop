package core

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"redshift/internal/healthprobe"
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
	return ProbeTargets(ctx, config, port, []healthprobe.Target{{URL: target}}, timeout)
}

func ProbeTargets(ctx context.Context, config []byte, port int, targets []healthprobe.Target, timeout time.Duration) (time.Duration, error) {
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
	return healthprobe.First(ctx, client, targets)
}
