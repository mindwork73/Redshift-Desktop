package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"

	"redshift/internal/singbox"
	"redshift/internal/sub"
)

const (
	serviceName = "RedShift"
	pipeName    = `\\.\pipe\RedShift`
	// SYSTEM and Administrators: full access; interactive users: read and
	// write (connect/disconnect/status/update). The service builds the core
	// config itself, so pipe clients cannot inject file paths or raw config.
	pipeSDDL = "D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GRGW;;;IU)"
	// Service data: SYSTEM and Administrators only (keys, saved request).
	privateSDDL = "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)"
	// Logs: readable by users, so «Открыть журналы» works from the window.
	logsSDDL = "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;FR;;;BU)"
)

func serviceRoot() string {
	base := os.Getenv("ProgramData")
	if base == "" {
		base = `C:\ProgramData`
	}
	return filepath.Join(base, "RedShift")
}

func serviceLogDir() string { return filepath.Join(serviceRoot(), "logs") }

func secureDir(dir, sddl string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil)
}

// --- service control (installer) --------------------------------------------

func installService() error {
	exe := selfPath()
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	cfg := mgr.Config{
		DisplayName:  "RedShift VPN",
		Description:  "Ядро RedShift VPN: держит туннель, чтобы окну RedShift не нужны были права администратора.",
		StartType:    mgr.StartAutomatic,
		ErrorControl: mgr.ErrorNormal,
	}
	s, err := m.OpenService(serviceName)
	if err == nil {
		cur, err := s.Config()
		if err == nil {
			cur.BinaryPathName = `"` + exe + `" --service`
			cur.DisplayName, cur.Description, cur.StartType = cfg.DisplayName, cfg.Description, cfg.StartType
			_ = s.UpdateConfig(cur)
		}
	} else {
		s, err = m.CreateService(serviceName, exe, cfg, "--service")
		if err != nil {
			return err
		}
	}
	defer s.Close()
	_ = s.SetRecoveryActions([]mgr.RecoveryAction{
		{Type: mgr.ServiceRestart, Delay: 2 * time.Second},
		{Type: mgr.ServiceRestart, Delay: 5 * time.Second},
		{Type: mgr.ServiceRestart, Delay: 30 * time.Second},
	}, 3600)
	if st, err := s.Query(); err == nil && st.State == svc.Running {
		return nil
	}
	return s.Start()
}

func stopService(s *mgr.Service) {
	st, err := s.Control(svc.Stop)
	if err != nil {
		return
	}
	for i := 0; i < 60 && st.State != svc.Stopped; i++ {
		time.Sleep(250 * time.Millisecond)
		if st, err = s.Query(); err != nil {
			return
		}
	}
}

// uninstallService removes the service with everything it left behind: its
// data folder (holds keys) and the logon entries of signed-in users.
func uninstallService() error {
	if err := deleteService(); err != nil {
		return err
	}
	removeAutoStartAllUsers()
	return os.RemoveAll(serviceRoot())
}

func deleteService() error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(serviceName)
	if err != nil {
		return nil
	}
	defer s.Close()
	stopService(s)
	return s.Delete()
}

// --- service body -------------------------------------------------------------

func runService() {
	root := serviceRoot()
	private := filepath.Join(root, "service")
	logs := serviceLogDir()
	_ = secureDir(root, privateSDDL)
	_ = secureDir(private, privateSDDL)
	_ = secureDir(logs, logsSDDL)
	if f, err := os.OpenFile(filepath.Join(logs, "service.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
		if fi, _ := f.Stat(); fi != nil && fi.Size() > maxAppLog {
			_ = f.Truncate(0)
		}
		log.SetOutput(f)
		log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	}
	geoip := filepath.Join(private, "geoip-ru.srs")
	_ = os.WriteFile(geoip, geoipRu, 0o600)
	v := &vpnService{runner: &coreRunner{dir: logs, geoip: geoip}, private: private}
	v.loadState()
	v.removeInstallerCopies()
	removeOldExecutable() // SYSTEM may delete RedShift.exe.old left by an update
	if err := svc.Run(serviceName, v); err != nil {
		log.Printf("service: %v", err)
	}
}

func (v *vpnService) Execute(_ []string, req <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}
	log.Printf("service: RedShift %s starting", Version)
	sd := pipeSDDL
	ln, err := winio.ListenPipe(pipeName, &winio.PipeConfig{SecurityDescriptor: sd, InputBufferSize: 1 << 16, OutputBufferSize: 1 << 16})
	if err != nil {
		log.Printf("service: pipe: %v", err)
		return true, 1
	}
	srv := &http.Server{Handler: v.handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	go v.restore(v.userGen.Load())
	status <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for c := range req {
		switch c.Cmd {
		case svc.Interrogate:
			status <- c.CurrentStatus
		case svc.Stop, svc.Shutdown:
			status <- svc.Status{State: svc.StopPending}
			log.Printf("service: stopping")
			_ = srv.Close()
			_ = v.runner.stop()
			return false, 0
		}
	}
	return false, 0
}

// restore reconnects at service start when the user asked for it (connect
// at startup) or once after an update. The network may not be up yet at
// boot, so it retries for a couple of minutes.

type serviceEngine struct {
	http *http.Client
}

func newServiceEngine() *serviceEngine {
	return &serviceEngine{http: &http.Client{
		Timeout: 90 * time.Second,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				d := 2 * time.Second
				return winio.DialPipe(pipeName, &d)
			},
			DisableKeepAlives: true,
		},
	}}
}

// serviceAvailable reports whether the RedShift service answers.
func serviceAvailable() (engine, bool) {
	e := newServiceEngine()
	_, err := e.call("/status", nil, 3*time.Second)
	return e, err == nil
}

func (e *serviceEngine) call(path string, body any, timeout time.Duration) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	method, rd := http.MethodGet, io.Reader(nil)
	if body != nil {
		method, rd = http.MethodPost, bytes.NewReader(mustJSON(body))
	} else if path != "/status" {
		method = http.MethodPost
	}
	req, _ := http.NewRequestWithContext(ctx, method, "http://redshift"+path, rd)
	resp, err := e.http.Do(req)
	if err != nil {
		return nil, errors.New("служба RedShift не отвечает — переустановите RedShift")
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(strings.TrimSpace(string(out)))
	}
	return out, nil
}

func (e *serviceEngine) Connect(s sub.Server, o singbox.Options, persist bool) error {
	o.Resolver = nil
	_, err := e.call("/connect", connectRequest{Server: s, Options: o, Persist: persist}, 60*time.Second)
	return err
}

func (e *serviceEngine) Stop() error {
	// a connect in progress finishes (up to 30 s) before the stop runs
	_, err := e.call("/stop", nil, 45*time.Second)
	return err
}

func (e *serviceEngine) Status() engineStatus {
	out, err := e.call("/status", nil, 3*time.Second)
	var st engineStatus
	if err != nil || json.Unmarshal(out, &st) != nil {
		return engineStatus{Unknown: true}
	}
	return st
}

func (e *serviceEngine) Running() bool  { return e.Status().Running }
func (e *serviceEngine) LogDir() string { return serviceLogDir() }

func (e *serviceEngine) Update(info UpdateInfo, path string) error {
	_, err := e.call("/update", updateRequest{Version: info.Version, URL: info.URL, SHA256: info.SHA256, Path: path}, 90*time.Second)
	if err != nil {
		return fmt.Errorf("служба отказалась ставить обновление: %w", err)
	}
	return nil
}

// relaunchAfterExit starts RedShift again a couple of seconds after this
// window exits (the single-instance lock would hand a new window straight
// back to this one while it is still running).
func relaunchAfterExit(exe string) {
	cmd := exec.Command("cmd.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: windows.CREATE_NO_WINDOW | windows.DETACHED_PROCESS,
		CmdLine:       `cmd.exe /C ping -n 4 127.0.0.1 >NUL & start "" "` + exe + `" --updated`,
	}
	if err := cmd.Start(); err != nil {
		log.Printf("update: relaunch: %v", err)
	}
}

// startInstaller runs a verified installer detached from the service, which
// the installer stops and restarts.
func launchInstaller(path string) error {
	cmd := exec.Command(path, "/S", "/svcupdate")
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP}
	return cmd.Start()
}

// Forget stops the service from reconnecting at boot.
func (e *serviceEngine) Forget() error {
	_, err := e.call("/forget", nil, 5*time.Second)
	return err
}

// relaunchElevated starts RedShift again with a UAC prompt. Used only when
// the service is missing, so the window can still run the core itself.
func relaunchElevated(arg string) error {
	verb, _ := windows.UTF16PtrFromString("runas")
	exe, _ := windows.UTF16PtrFromString(selfPath())
	args, _ := windows.UTF16PtrFromString(arg)
	return windows.ShellExecute(0, verb, exe, args, nil, windows.SW_SHOWNORMAL)
}
