package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"redshift/internal/singbox"
	"redshift/internal/sub"
)

// The service side that does not depend on Windows APIs: state, request
// handling and update verification (tested on any platform).

type svcState struct {
	Connected  bool            `json:"connected"`
	Persist    bool            `json:"persist"`
	ResumeOnce bool            `json:"resumeOnce"`
	Request    *connectRequest `json:"request,omitempty"`
}

type connectRequest struct {
	Server  sub.Server      `json:"server"`
	Options singbox.Options `json:"options"`
	Persist bool            `json:"persist"`
}

type updateRequest struct {
	Version string `json:"version"`
	URL     string `json:"url"`
	SHA256  string `json:"sha256"`
	Path    string `json:"path"`
}

type vpnService struct {
	runner  *coreRunner
	private string
	mu      sync.Mutex
	state   svcState
	// userGen grows with every connect/stop/forget from the window; a boot
	// restore started under an older value gives up.
	userGen atomic.Int64
}

// restorePause is the base delay between restore attempts (shorter in tests).
var restorePause = 5 * time.Second

// removeInstallerCopies deletes installers left by earlier updates (one that
// is still running stays locked and goes next time).
func (v *vpnService) removeInstallerCopies() {
	old, _ := filepath.Glob(filepath.Join(v.private, "RedShift-Setup-*.exe"))
	for _, p := range old {
		_ = os.Remove(p)
	}
}

func (v *vpnService) statePath() string { return filepath.Join(v.private, "state.json") }

func (v *vpnService) loadState() {
	raw, err := os.ReadFile(v.statePath())
	if err == nil {
		_ = json.Unmarshal(raw, &v.state)
	}
}

func (v *vpnService) saveStateLocked() {
	_ = os.WriteFile(v.statePath(), mustJSON(v.state), 0o600)
}

func (v *vpnService) restore(gen int64) {
	wanted := func() bool { return v.userGen.Load() == gen }
	v.mu.Lock()
	st := v.state
	// Persist («подключаться при запуске») reconnects at every boot, even
	// though logging off disconnects; ResumeOnce restores the session an
	// update interrupted.
	resume := st.Request != nil && (st.Persist || (st.ResumeOnce && st.Connected))
	v.state.ResumeOnce = false
	v.saveStateLocked()
	v.mu.Unlock()
	if !resume {
		return
	}
	for attempt := 0; attempt < 8; attempt++ {
		if v.runner.status().Running {
			return
		}
		err := v.runner.connectIf(st.Request.Server, st.Request.Options, wanted)
		if errors.Is(err, errSuperseded) {
			log.Printf("service: restore cancelled by the user")
			return
		}
		if err == nil {
			log.Printf("service: restored connection to %q", st.Request.Server.Name)
			return
		}
		log.Printf("service: restore attempt %d: %v", attempt+1, err)
		time.Sleep(time.Duration(attempt+1) * restorePause)
	}
}

func (v *vpnService) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/status", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, v.runner.status())
	})
	mux.HandleFunc("/connect", func(w http.ResponseWriter, r *http.Request) {
		var req connectRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 32<<20)).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		v.userGen.Add(1)
		if err := v.runner.connect(req.Server, req.Options); err != nil {
			log.Printf("service: connect %q: %v", req.Server.Name, err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		log.Printf("service: connected %q (%s)", req.Server.Name, req.Server.Protocol)
		v.mu.Lock()
		v.state = svcState{Connected: true, Persist: req.Persist, Request: &req}
		v.saveStateLocked()
		v.mu.Unlock()
		writeJSON(w, v.runner.status())
	})
	mux.HandleFunc("/stop", func(w http.ResponseWriter, _ *http.Request) {
		v.userGen.Add(1)
		err := v.runner.stop()
		v.mu.Lock()
		v.state.Connected = false
		v.saveStateLocked()
		v.mu.Unlock()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		log.Printf("service: disconnected")
		writeJSON(w, v.runner.status())
	})
	mux.HandleFunc("/forget", func(w http.ResponseWriter, _ *http.Request) {
		// «Подключаться при запуске» was turned off: do not reconnect at boot
		v.userGen.Add(1)
		v.mu.Lock()
		v.state.Persist = false
		if v.state.Request != nil {
			v.state.Request.Persist = false
		}
		v.saveStateLocked()
		v.mu.Unlock()
		writeJSON(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("/update", func(w http.ResponseWriter, r *http.Request) {
		var req updateRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := v.update(req); err != nil {
			log.Printf("service: update refused: %v", err)
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	})
	return mux
}

// update runs an installer on behalf of the window. It runs as SYSTEM, so it
// only accepts the exact file that latest.json on redpillcloud.ru describes:
// the service fetches the manifest itself and checks the sha256 of a private
// copy of the file before starting it.
func (v *vpnService) update(req updateRequest) error {
	if err := trustedDownload(req.URL); err != nil {
		return err
	}
	via := func() *http.Client {
		if !v.runner.status().Running {
			return nil
		}
		proxy, _ := url.Parse("http://127.0.0.1:" + strconv.Itoa(singbox.MixedPort))
		return &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{Proxy: http.ProxyURL(proxy)}}
	}
	info, err := fetchManifest(via)
	if err != nil {
		return err
	}
	if info.Version != req.Version || info.URL != req.URL || !strings.EqualFold(info.SHA256, req.SHA256) || len(info.SHA256) != 64 {
		return errors.New("запрос не совпадает с манифестом обновлений")
	}
	fi, err := os.Stat(req.Path)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxInstallerSize {
		return errors.New("файл установщика не найден")
	}
	data, err := os.ReadFile(req.Path)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), info.SHA256) {
		return errors.New("контрольная сумма установщика не совпала")
	}
	v.removeInstallerCopies()
	f, err := os.CreateTemp(v.private, "RedShift-Setup-*.exe")
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, bytes.NewReader(data)); err != nil {
		f.Close()
		return err
	}
	f.Close()
	v.mu.Lock()
	v.state.ResumeOnce = v.runner.status().Running
	v.saveStateLocked()
	v.mu.Unlock()
	if err := startInstaller(f.Name()); err != nil {
		return err
	}
	log.Printf("service: installing %s", info.Version)
	return nil
}

// startInstallerHook lets tests observe the installer launch.
var startInstallerHook = launchInstaller

func startInstaller(path string) error { return startInstallerHook(path) }

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// --- client used by the window ------------------------------------------------
