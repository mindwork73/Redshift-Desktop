package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"redshift/internal/apps"
	"redshift/internal/healthprobe"
	"redshift/internal/singbox"
	"redshift/internal/sites"
	"redshift/internal/store"
	"redshift/internal/sub"
)

const (
	updateURLDefault = "https://www.redpillcloud.ru/app/latest.json"
	probeURL         = "https://www.gstatic.com/generate_204"
	botURL           = "https://t.me/redpillcloudbot"
	refreshAge       = 6 * time.Hour
)

type App struct {
	ctx        context.Context
	dir        string
	store      *store.Store
	eng        engine
	exePath    string // RedShift.exe at start (an update may rename the running file)
	updating   bool   // window is closing for an update: keep the tunnel up
	subs       *sub.Client
	mu         sync.Mutex
	activeID   string
	lastErr    string
	tray       *tray
	upd        updater
	healthStop context.CancelFunc
	fo         failoverState
	dnsDirect  bool // server down and no replacement: DNS goes direct
	speedMu    sync.Mutex
	speedStop  context.CancelFunc
}

type State struct {
	Version   string         `json:"version"`
	Sources   []store.Source `json:"sources"`
	Selected  string         `json:"selected"`
	Settings  store.Settings `json:"settings"`
	Connected bool           `json:"connected"`
	ActiveID  string         `json:"activeId"`
	Error     string         `json:"error,omitempty"`
	Notice    string         `json:"notice,omitempty"`
	IsAdmin   bool           `json:"isAdmin"`
}

func NewApp() *App {
	a := &App{subs: sub.NewClient("RedShift-Desktop/" + Version), eng: newLocalEngine("", "")}
	a.subs.Via = func() *http.Client { return a.tunnelClient(30 * time.Second) }
	return a
}

// tunnelClient returns an HTTP client that goes through the active tunnel,
// or nil when disconnected. The app's own requests normally bypass the VPN.
func (a *App) tunnelClient(timeout time.Duration) *http.Client {
	st := a.eng.Status()
	if !st.Running {
		return nil
	}
	return &http.Client{Timeout: timeout, Transport: &http.Transport{Proxy: http.ProxyURL(st.proxy())}}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	dir, err := store.Dir()
	if err != nil {
		a.lastErr = err.Error()
		return
	}
	a.dir = dir
	a.openAppLog()
	a.exePath = selfPath()
	a.eng = a.pickEngine()
	log.Printf("start: RedShift %s admin=%v engine=%T", Version, isAdmin(), a.eng)
	st, err := store.Open(dir)
	if err != nil {
		a.lastErr = err.Error()
		return
	}
	a.store = st
	removeOldExecutable()
	removePrototypeLeftovers(dir)
	go a.syncAutoStart()
	a.checkUpdateOutcome()
	a.tray = startTray(a)
	_ = os.WriteFile(a.geoipPath(), geoipRu, 0o600)
	go a.refreshStale()
	go a.updateLoop()
	if es := a.eng.Status(); es.Running {
		// The service kept (or restored) the tunnel while the window was
		// closed: show it as connected instead of reconnecting.
		log.Printf("start: service already connected to %s", es.ServerID)
		_ = st.Update(func(d *store.Data) { d.ResumeAfterUpdate = false })
		a.mu.Lock()
		a.activeID = es.ServerID
		a.mu.Unlock()
		a.startHealth(es.ServerID)
		a.emit()
	} else if hasArg("--connect") {
		go func() { _, _ = a.Connect() }()
	} else if st.Snapshot().ResumeAfterUpdate {
		go a.resumeAfterUpdate()
	} else if st.Snapshot().Settings.AutoConnect {
		go func() {
			if _, err := a.Connect(); err != nil {
				a.emit()
			}
		}()
	}
}

func (a *App) shutdown(context.Context) {
	if !a.isUpdating() {
		_ = a.eng.Stop()
	}
}

func (a *App) geoipPath() string { return filepath.Join(a.dir, "geoip-ru.srs") }

// pickEngine prefers the RedShift service; an elevated window without the
// service (portable run, old install) runs the core itself.
func (a *App) pickEngine() engine {
	e, ok := serviceAvailable()
	for i := 0; !ok && e != nil && i < 2; i++ {
		time.Sleep(time.Second) // just installed: the service may still be starting
		e, ok = serviceAvailable()
	}
	if ok {
		return e
	}
	if isAdmin() {
		return newLocalEngine(a.dir, a.geoipPath())
	}
	if e != nil {
		return e // errors will say the service is missing
	}
	return newLocalEngine(a.dir, a.geoipPath())
}

func (a *App) canConnect() bool {
	if _, local := a.eng.(*localEngine); local {
		return isAdmin()
	}
	return true
}

func (a *App) isUpdating() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.updating
}

func (a *App) emit() {
	state := a.GetState()
	if a.tray != nil {
		a.tray.update(state, false)
	}
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "state", state)
	}
}

func (a *App) GetState() State {
	s := State{Version: Version, IsAdmin: a.canConnect()}
	if a.store != nil {
		d := a.store.Snapshot()
		s.Sources, s.Selected, s.Settings = d.Sources, d.SelectedID, d.Settings
	}
	a.mu.Lock()
	s.Connected, s.ActiveID, s.Error = a.eng.Running(), a.activeID, a.lastErr
	a.mu.Unlock()
	s.Notice = a.notice()
	return s
}

func (a *App) fail(err error) (State, error) {
	log.Printf("error: %v", err)
	a.mu.Lock()
	a.lastErr = err.Error()
	a.mu.Unlock()
	a.emit()
	return a.GetState(), err
}

func (a *App) clearError() {
	a.mu.Lock()
	a.lastErr = ""
	a.mu.Unlock()
}

func (a *App) Import(input string) (State, error) {
	if a.store == nil {
		return a.fail(errors.New("хранилище не открыто"))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	res, err := a.subs.Import(ctx, input)
	if err != nil {
		return a.fail(err)
	}
	isLink := sub.IsDirectLink(input)
	err = a.store.Update(func(d *store.Data) {
		d.Upsert(store.Source{URL: res.URL, IsLink: isLink, Servers: res.Servers, Profile: res.Profile, UpdatedAt: time.Now()})
		if isLink && len(res.Servers) > 0 {
			d.SelectedID = res.Servers[0].ID
			d.SelectionChecked = true
		}
	})
	if err != nil {
		return a.fail(err)
	}
	a.clearError()
	a.emit()
	return a.GetState(), nil
}

func (a *App) Refresh() (State, error) {
	if a.store == nil {
		return a.GetState(), nil
	}
	var errs []string
	for _, src := range a.store.Snapshot().Sources {
		if src.IsLink {
			continue
		}
		if err := a.refreshSource(src.URL); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if len(errs) > 0 {
		return a.fail(errors.New(strings.Join(errs, "; ")))
	}
	a.clearError()
	a.emit()
	return a.GetState(), nil
}

func (a *App) refreshSource(u string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	res, err := a.subs.Fetch(ctx, u)
	if err != nil {
		return err
	}
	return a.store.Update(func(d *store.Data) {
		d.Upsert(store.Source{URL: u, Servers: res.Servers, Profile: res.Profile, UpdatedAt: time.Now()})
	})
}

func (a *App) refreshStale() {
	for _, src := range a.store.Snapshot().Sources {
		if !src.IsLink && time.Since(src.UpdatedAt) > refreshAge {
			_ = a.refreshSource(src.URL)
		}
	}
	a.emit()
}

func (a *App) RemoveSource(u string) (State, error) {
	if err := a.store.Update(func(d *store.Data) { d.Remove(u) }); err != nil {
		return a.fail(err)
	}
	a.emit()
	return a.GetState(), nil
}

func (a *App) Select(id string) (State, error) {
	a.clearNotice()
	a.setDNSDirect(false)
	if err := a.store.Update(func(d *store.Data) { d.SelectedID, d.SelectionChecked = id, true }); err != nil {
		return a.fail(err)
	}
	if a.eng.Running() {
		return a.Connect()
	}
	a.emit()
	return a.GetState(), nil
}

// startupSettings keeps «Подключаться при запуске» and «Запускать вместе с
// Windows» consistent: with the service the tunnel comes up at boot, so a
// user who asked for that also needs the window in the tray to control it.
// (0.1.15–0.1.19 allowed a running VPN with no window and no tray icon.)
func startupSettings(s store.Settings) store.Settings {
	if s.AutoConnect {
		s.AutoStart = true
	}
	return s
}

func (a *App) SaveSettings(s store.Settings) (State, error) {
	s = startupSettings(s)
	if !s.AutoConnect && a.store.Snapshot().Settings.AutoConnect {
		if f, ok := a.eng.(interface{ Forget() error }); ok {
			_ = f.Forget()
		}
	}
	if s.AutoStart != a.store.Snapshot().Settings.AutoStart {
		if err := setAutoStart(s.AutoStart); err != nil {
			log.Printf("autostart: %v", err)
			return a.fail(errors.New("не удалось настроить автозапуск: " + err.Error()))
		}
		log.Printf("autostart: %v", s.AutoStart)
	}
	if err := a.store.Update(func(d *store.Data) {
		s.SiteMode = d.Settings.SiteMode
		s.AppMode = d.Settings.AppMode
		d.Settings = s
	}); err != nil {
		return a.fail(err)
	}
	if a.eng.Running() {
		return a.Connect()
	}
	a.emit()
	return a.GetState(), nil
}

func (a *App) Connect() (State, error) {
	if a.store == nil {
		return a.fail(errors.New("хранилище не открыто"))
	}
	if !a.canConnect() {
		// No service and no rights: restart elevated (one UAC prompt) and
		// connect there, as versions before the service did.
		log.Printf("connect: service unavailable, restarting elevated")
		if err := relaunchElevated("--connect"); err == nil {
			go func() { time.Sleep(300 * time.Millisecond); a.quit() }()
			return a.GetState(), nil
		}
		return a.fail(errors.New("служба RedShift не запущена: переустановите RedShift или запустите его от имени администратора"))
	}
	d := a.store.Snapshot()
	server, ok := d.Find(d.SelectedID)
	if !ok {
		return a.fail(errors.New("выберите сервер"))
	}
	if a.tray != nil {
		a.tray.update(a.GetState(), true)
	}
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "connecting")
	}
	if !d.SelectionChecked && !a.eng.Running() {
		server = a.pickFirstServer(server)
		d = a.store.Snapshot()
	}
	opts := singbox.Options{
		Mode:         singbox.RoutingMode(d.Settings.Mode),
		BypassRussia: d.Settings.BypassRussia,
		BlockAds:     d.Settings.BlockAds,
		SiteMode:     d.Settings.SiteMode,
		LogLevel:     "info",
	}
	a.mu.Lock()
	opts.DNSDirect = a.dnsDirect
	a.mu.Unlock()
	if d.Settings.VerboseLog {
		opts.LogLevel = "debug"
	}
	opts.SiteDomains, opts.SiteCIDRs = sites.Split(d.ActiveSites())
	if d.Settings.AppMode != "" && d.Settings.AppMode != apps.ModeOff {
		opts.AppMode, opts.Apps = d.Settings.AppMode, d.Apps
	}
	log.Printf("connect: server=%q proto=%s endpoint=%s:%d mode=%s sites=%s(%d) dnsDirect=%v",
		server.Name, server.Protocol, server.Address, server.Port, d.Settings.Mode, d.Settings.SiteMode, len(d.ActiveSites()), opts.DNSDirect)
	if err := a.eng.Connect(server, opts, d.Settings.AutoConnect); err != nil {
		return a.fail(fmt.Errorf("не удалось подключиться: %w", err))
	}
	log.Printf("connect: core started")
	a.mu.Lock()
	a.activeID, a.lastErr = server.ID, ""
	a.mu.Unlock()
	a.startHealth(server.ID)
	a.emit()
	return a.GetState(), nil
}

func (a *App) Disconnect() (State, error) {
	a.stopHealth()
	a.setDNSDirect(false)
	a.clearNotice()
	err := a.eng.Stop()
	a.mu.Lock()
	a.activeID = ""
	a.mu.Unlock()
	if err != nil {
		return a.fail(err)
	}
	a.clearError()
	a.emit()
	return a.GetState(), nil
}

func (a *App) TestConnection() (int, error) {
	st := a.eng.Status()
	if !st.Running {
		return 0, errors.New("не подключено")
	}
	client := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{Proxy: http.ProxyURL(st.proxy())}}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	latency, err := healthprobe.First(ctx, client, healthprobe.DefaultTargets)
	if err != nil {
		log.Printf("probe: failed: %v", err)
		return 0, errors.New("туннель поднят, но через него нет ответа (10 с). Подробности — в журнале core.log")
	}
	ms := int(latency.Milliseconds())
	log.Printf("probe: ok %d ms", ms)
	return ms, nil
}

func (a *App) PingServer(id string) (int, error) {
	snap := a.store.Snapshot()
	server, ok := snap.Find(id)
	if !ok {
		return 0, errors.New("сервер не найден")
	}
	if server.IsAmnezia() || server.Protocol == sub.ProtoHysteria2 {
		return 0, errors.New("UDP")
	}
	start := time.Now()
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(server.Address, strconv.Itoa(server.Port)), 4*time.Second)
	if err != nil {
		return 0, err
	}
	conn.Close()
	return int(time.Since(start).Milliseconds()), nil
}

func (a *App) OpenURL(u string) {
	if strings.HasPrefix(u, "https://") {
		runtime.BrowserOpenURL(a.ctx, u)
	}
}

func (a *App) OpenBot() { runtime.BrowserOpenURL(a.ctx, botURL) }

func (a *App) PasteFromClipboard() string {
	text, _ := runtime.ClipboardGetText(a.ctx)
	return strings.TrimSpace(text)
}

func newer(latest, current string) bool {
	parse := func(v string) []int {
		var out []int
		for _, p := range strings.Split(strings.TrimPrefix(strings.TrimSpace(v), "v"), ".") {
			n, _ := strconv.Atoi(strings.TrimFunc(p, func(r rune) bool { return r < '0' || r > '9' }))
			out = append(out, n)
		}
		return out
	}
	l, c := parse(latest), parse(current)
	for i := 0; i < len(l) || i < len(c); i++ {
		var x, y int
		if i < len(l) {
			x = l[i]
		}
		if i < len(c) {
			y = c[i]
		}
		if x != y {
			return x > y
		}
	}
	return false
}

func redact(cfg []byte) []byte {
	var m map[string]any
	if json.Unmarshal(cfg, &m) != nil {
		return nil
	}
	var walk func(v any)
	walk = func(v any) {
		switch t := v.(type) {
		case map[string]any:
			for k, val := range t {
				switch k {
				case "private_key", "pre_shared_key", "password", "uuid", "public_key":
					t[k] = "***"
				default:
					walk(val)
				}
			}
		case []any:
			for _, x := range t {
				walk(x)
			}
		}
	}
	walk(m)
	out, _ := json.MarshalIndent(m, "", "  ")
	return out
}

// syncAutoStart re-registers the logon task on every start so it keeps
// pointing at the current executable (the install folder may change).
func (a *App) syncAutoStart() {
	cur := a.store.Snapshot().Settings
	if fixed := startupSettings(cur); fixed.AutoStart != cur.AutoStart {
		log.Printf("autostart: enabled because «connect at startup» is on")
		_ = a.store.Update(func(d *store.Data) { d.Settings.AutoStart = true })
		a.emit()
	}
	if !a.store.Snapshot().Settings.AutoStart {
		return
	}
	if err := setAutoStart(true); err != nil {
		log.Printf("autostart: refresh failed: %v", err)
	}
}

// removePrototypeLeftovers deletes files of the old Kotlin prototype that
// shared the %APPDATA%\RedShift folder. Each item is recognised by content
// the current app never writes.
func removePrototypeLeftovers(dir string) {
	if _, err := os.Stat(filepath.Join(dir, "engine", "sing-box.exe")); err == nil {
		_ = os.RemoveAll(filepath.Join(dir, "engine"))
		log.Printf("cleanup: removed prototype engine folder")
	}
	if _, err := os.Stat(filepath.Join(dir, "singbox", "config.json")); err == nil {
		_ = os.RemoveAll(filepath.Join(dir, "singbox"))
	}
	if raw, err := os.ReadFile(filepath.Join(dir, "settings.json")); err == nil && strings.Contains(string(raw), "cached_servers_json") {
		_ = os.Remove(filepath.Join(dir, "settings.json"))
		for _, f := range []string{"engine.log", "debug.log", "redshift.lock"} {
			_ = os.Remove(filepath.Join(dir, f))
		}
		log.Printf("cleanup: removed prototype settings and logs")
	}
}

func hasArg(name string) bool {
	for _, a := range os.Args[1:] {
		if a == name {
			return true
		}
	}
	return false
}
