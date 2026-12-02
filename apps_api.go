package main

import (
	"errors"
	"sort"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"redshift/internal/apps"
	"redshift/internal/store"
)

type AppsView struct {
	Mode apps.Mode `json:"mode"`
	Apps []string  `json:"apps"`
}

type RunningApp struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

func (a *App) appsView() AppsView {
	d := a.store.Snapshot()
	mode := d.Settings.AppMode
	if mode == "" {
		mode = apps.ModeOff
	}
	return AppsView{Mode: mode, Apps: append([]string{}, d.Apps...)}
}

func (a *App) GetApps() AppsView { return a.appsView() }

func (a *App) SetAppMode(mode string) (State, error) {
	m := apps.Mode(mode)
	switch m {
	case apps.ModeOff, apps.ModeOnly, apps.ModeExcept:
	default:
		return a.fail(errors.New("неизвестный режим: " + mode))
	}
	if err := a.store.Update(func(d *store.Data) { d.Settings.AppMode = m }); err != nil {
		return a.fail(err)
	}
	return a.reapply()
}

func (a *App) changeApps(fn func([]string) []string) (AppsView, error) {
	if err := a.store.Update(func(d *store.Data) { d.Apps = fn(d.Apps) }); err != nil {
		return AppsView{}, err
	}
	if m := a.store.Snapshot().Settings.AppMode; m == apps.ModeOnly || m == apps.ModeExcept {
		if _, err := a.reapply(); err != nil {
			return a.appsView(), err
		}
	}
	return a.appsView(), nil
}

// AddApps adds executable names or paths (one per line or several).
func (a *App) AddApps(entries []string) (AppsView, error) {
	var parts []string
	for _, e := range entries {
		parts = append(parts, strings.FieldsFunc(e, func(r rune) bool { return r == '\n' || r == '\r' || r == ',' || r == ';' })...)
	}
	added := 0
	v, err := a.changeApps(func(l []string) []string {
		var out []string
		out, added = apps.Merge(l, parts)
		return out
	})
	if err == nil && added == 0 {
		return v, errors.New("ничего не добавлено: приложение уже в списке или имя не похоже на программу")
	}
	return v, err
}

func (a *App) RemoveApp(entry string) (AppsView, error) {
	return a.changeApps(func(l []string) []string { return apps.Remove(l, entry) })
}

func (a *App) ClearApps() (AppsView, error) {
	return a.changeApps(func([]string) []string { return nil })
}

// BrowseApps opens a file dialog for .exe files and returns their paths.
func (a *App) BrowseApps() ([]string, error) {
	return runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Выберите программы",
		Filters: []runtime.FileFilter{{DisplayName: "Программы (*.exe)", Pattern: "*.exe"}},
	})
}

// RunningApps lists programs running now (one entry per executable name),
// leaving out Windows components and RedShift itself.
func (a *App) RunningApps() []RunningApp {
	list := runningApps()
	self := strings.ToLower(apps.Name(selfPath()))
	seen := map[string]bool{}
	var out []RunningApp
	for _, r := range list {
		k := strings.ToLower(r.Name)
		if seen[k] || k == self {
			continue
		}
		seen[k] = true
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}
