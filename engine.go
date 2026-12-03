package main

import (
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"redshift/internal/core"
	"redshift/internal/singbox"
	"redshift/internal/sub"
)

// engine runs the VPN core. With the RedShift service installed the core
// lives in the service (LocalSystem) and the window runs without
// administrator rights; otherwise an elevated window runs it in-process.
type engine interface {
	Connect(s sub.Server, o singbox.Options, persist bool) error
	Stop() error
	Running() bool
	Status() engineStatus
	LogDir() string
}

type engineStatus struct {
	Running  bool   `json:"running"`
	ServerID string `json:"serverId"`
	Version  string `json:"version"`
	// MixedPort is the local proxy port of the running core.
	MixedPort int `json:"mixedPort,omitempty"`
	// Unknown: the service did not answer, so Running says nothing.
	Unknown bool `json:"-"`
}

// proxy is the local proxy that leads into the tunnel.
func (s engineStatus) proxy() *url.URL {
	port := s.MixedPort
	if port == 0 {
		port = singbox.MixedPort
	}
	return &url.URL{Scheme: "http", Host: net.JoinHostPort("127.0.0.1", strconv.Itoa(port))}
}

// pickMixedPort returns the preferred port, or a free one when another program
// (v2rayN and similar clients use 10809 too) already listens there.
func pickMixedPort(preferred int) int {
	for _, port := range []int{preferred, 0} {
		l, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
		if err != nil {
			continue
		}
		got := l.Addr().(*net.TCPAddr).Port
		l.Close()
		if got != preferred {
			log.Printf("core: local port %d is busy, using %d", preferred, got)
		}
		return got
	}
	return preferred
}

// coreRunner owns one core instance and the files around it. It is used by
// the in-process engine and by the service, which builds the config itself
// from a server and options so a caller can never inject raw core config.
type coreRunner struct {
	mu       sync.Mutex
	core     core.Core
	dir      string // log + last-config directory
	geoip    string
	serverID atomic.Value // string; read without mu so status never waits for a start
	watch    sync.Once
	port     atomic.Int64 // local proxy port of the current core
}

var errSuperseded = errors.New("superseded by a newer request")

func (r *coreRunner) connect(s sub.Server, o singbox.Options) error {
	return r.connectIf(s, o, nil)
}

// connectIf connects unless wanted (checked once the lock is held, so a stop
// that came first always wins) reports false.
func (r *coreRunner) connectIf(s sub.Server, o singbox.Options, wanted func() bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if wanted != nil && !wanted() {
		return errSuperseded
	}
	o.LogPath = filepath.Join(r.dir, "core.log")
	o.GeoIPRuPath = r.geoip
	o.SelfPath = selfPath()
	o.Resolver = nil
	switch o.LogLevel {
	case "debug", "info", "warn":
	default:
		o.LogLevel = "info"
	}
	// A running core holds its own port and releases it below.
	o.MixedPort = int(r.port.Load())
	if o.MixedPort == 0 || !r.core.Running() {
		o.MixedPort = pickMixedPort(singbox.MixedPort)
	}
	cfg, err := singbox.Build(s, o)
	if err != nil {
		return err
	}
	_ = os.WriteFile(filepath.Join(r.dir, "last-config.json"), redact(cfg), 0o600)
	_ = r.core.Stop()
	r.serverID.Store("")
	r.port.Store(int64(o.MixedPort))
	_ = os.Rename(o.LogPath, filepath.Join(r.dir, "core.prev.log"))
	if err := r.core.Start(cfg); err != nil {
		return err
	}
	r.serverID.Store(s.ID)
	r.watch.Do(func() { go watchCoreLogs(r.dir) })
	return nil
}

func (r *coreRunner) stop() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.serverID.Store("")
	return r.core.Stop()
}

func (r *coreRunner) status() engineStatus {
	running := r.core.Running()
	st := engineStatus{Running: running, Version: Version}
	if running {
		st.ServerID, _ = r.serverID.Load().(string)
		st.MixedPort = int(r.port.Load())
	}
	return st
}

// localEngine runs the core inside the (elevated) window process.
type localEngine struct{ r *coreRunner }

func newLocalEngine(dir, geoip string) *localEngine {
	return &localEngine{r: &coreRunner{dir: dir, geoip: geoip}}
}

func (e *localEngine) Connect(s sub.Server, o singbox.Options, _ bool) error {
	return e.r.connect(s, o)
}
func (e *localEngine) Stop() error          { return e.r.stop() }
func (e *localEngine) Running() bool        { return e.r.core.Running() }
func (e *localEngine) Status() engineStatus { return e.r.status() }
func (e *localEngine) LogDir() string       { return e.r.dir }

// watchCoreLogs keeps core.log under maxCoreLog: sing-box appends to it for
// the whole session, and at debug level a busy day fills hundreds of MB.
// Truncating in place is safe: the core opens the file with O_APPEND.
func watchCoreLogs(dir string) {
	for range time.Tick(time.Minute) {
		for _, name := range []string{"core.log", "core.prev.log"} {
			path := filepath.Join(dir, name)
			fi, err := os.Stat(path)
			if err != nil || fi.Size() <= maxCoreLog {
				continue
			}
			if err := os.Truncate(path, 0); err == nil {
				log.Printf("logs: %s exceeded %d MB, truncated", name, maxCoreLog>>20)
			}
		}
	}
}

func mustJSON(v any) []byte { b, _ := json.Marshal(v); return b }
