package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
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
}

func (r *coreRunner) connect(s sub.Server, o singbox.Options) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	o.LogPath = filepath.Join(r.dir, "core.log")
	o.GeoIPRuPath = r.geoip
	o.SelfPath = selfPath()
	o.Resolver = nil
	switch o.LogLevel {
	case "debug", "info", "warn":
	default:
		o.LogLevel = "info"
	}
	cfg, err := singbox.Build(s, o)
	if err != nil {
		return err
	}
	_ = os.WriteFile(filepath.Join(r.dir, "last-config.json"), redact(cfg), 0o600)
	_ = r.core.Stop()
	r.serverID.Store("")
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
