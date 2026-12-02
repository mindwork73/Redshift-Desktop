package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
)

const (
	maxAppLog  = 2 << 20
	maxCoreLog = 64 << 20
)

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
		if d := a.eng.LogDir(); d != "" && d != a.dir {
			_ = exec.Command("explorer", d).Start() // core logs of the service
		}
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
