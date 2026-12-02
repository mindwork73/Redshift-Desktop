package main

import (
	_ "embed"
	goruntime "runtime"
	"sync"

	"github.com/energye/systray"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed assets/tray-on.ico
var trayIconOn []byte

//go:embed assets/tray-off.ico
var trayIconOff []byte

type tray struct {
	app      *App
	mu       sync.Mutex
	ready    bool
	status   *systray.MenuItem
	server   *systray.MenuItem
	toggle   *systray.MenuItem
	lastView string
}

func startTray(a *App) *tray {
	t := &tray{app: a}
	go func() {
		goruntime.LockOSThread()
		systray.Run(t.onReady, func() {})
	}()
	return t
}

func (t *tray) onReady() {
	systray.SetIcon(trayIconOff)
	systray.SetTooltip("RedShift — не подключено")
	systray.SetOnClick(func(systray.IMenu) { t.app.showWindow() })
	systray.SetOnDClick(func(systray.IMenu) { t.app.showWindow() })
	systray.SetOnRClick(func(menu systray.IMenu) { _ = menu.ShowMenu() })

	t.status = systray.AddMenuItem("Не подключено", "")
	t.status.Disable()
	t.server = systray.AddMenuItem("Сервер не выбран", "")
	t.server.Disable()
	systray.AddSeparator()
	t.toggle = systray.AddMenuItem("Подключить", "")
	t.toggle.Click(func() { go t.app.toggleFromTray() })
	show := systray.AddMenuItem("Открыть RedShift", "")
	show.Click(t.app.showWindow)
	systray.AddSeparator()
	quit := systray.AddMenuItem("Выход", "Отключить VPN и закрыть RedShift")
	quit.Click(t.app.quit)

	t.mu.Lock()
	t.ready = true
	t.mu.Unlock()
	t.update(t.app.GetState(), false)
}

func (t *tray) update(s State, connecting bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.ready {
		return
	}
	serverName := "Сервер не выбран"
	for _, src := range s.Sources {
		for _, srv := range src.Servers {
			if srv.ID == s.Selected {
				serverName = srv.Flag + " " + srv.Name
			}
		}
	}
	var status, tooltip, action string
	icon := trayIconOff
	switch {
	case connecting:
		status, tooltip, action = "Подключение…", "RedShift — подключение…", "Отключить"
	case s.Connected:
		status, tooltip, action, icon = "● Подключено", "RedShift — подключено\n"+serverName, "Отключить", trayIconOn
	default:
		status, tooltip, action = "Не подключено", "RedShift — не подключено", "Подключить"
	}
	view := status + "|" + serverName + "|" + action
	if view == t.lastView {
		return
	}
	t.lastView = view
	systray.SetIcon(icon)
	systray.SetTooltip(tooltip)
	t.status.SetTitle(status)
	t.server.SetTitle(serverName)
	t.toggle.SetTitle(action)
	if connecting {
		t.toggle.Disable()
	} else {
		t.toggle.Enable()
	}
}

func (a *App) showWindow() {
	if a.ctx == nil {
		return
	}
	runtime.WindowShow(a.ctx)
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowSetAlwaysOnTop(a.ctx, true)
	runtime.WindowSetAlwaysOnTop(a.ctx, false)
}

func (a *App) toggleFromTray() {
	if a.eng.Running() {
		_, _ = a.Disconnect()
		return
	}
	_, _ = a.Connect()
}

func (a *App) quit() {
	if !a.isUpdating() {
		_ = a.eng.Stop()
	}
	systray.Quit()
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
}
