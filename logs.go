package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"sync"
	"time"
)

const (
	maxAppLog  = 2 << 20
	maxCoreLog = 64 << 20
)

func (a *App) coreLogPath() string { return filepath.Join(a.dir, "core.log") }

func (a *App) openAppLog() {
	path := filepath.Join(a.dir, "app.log")
	if fi, err := os.Stat(path); err == nil && fi.Size() > maxAppLog {
		_ = os.Rename(path, path+".old")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	log.SetOutput(f)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
}

func (a *App) OpenLogs() {
	if a.dir == "" {
		return
	}
	if goruntime.GOOS == "windows" {
		_ = exec.Command("explorer", a.dir).Start()
	}
}

func selfPath() string {
	p, err := os.Executable()
	if err != nil {
		return ""
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	return p
}

var logWatchOnce sync.Once

// startLogWatch keeps core.log under maxCoreLog: sing-box appends to it for
// the whole session, and at debug level a busy day fills hundreds of MB.
// Truncating in place is safe: the core opens the file with O_APPEND, so its
// next write lands at the new end.
func (a *App) startLogWatch() {
	logWatchOnce.Do(func() {
		go func() {
			for range time.Tick(time.Minute) {
				for _, name := range []string{"core.log", "core.prev.log"} {
					path := filepath.Join(a.dir, name)
					fi, err := os.Stat(path)
					if err != nil || fi.Size() <= maxCoreLog {
						continue
					}
					if err := os.Truncate(path, 0); err == nil {
						log.Printf("logs: %s exceeded %d MB, truncated", name, maxCoreLog>>20)
					}
				}
			}
		}()
	})
}
