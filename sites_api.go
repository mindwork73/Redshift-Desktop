package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"redshift/internal/sites"
	"redshift/internal/store"
)

type SitesView struct {
	Mode    sites.Mode    `json:"mode"`
	Entries []sites.Entry `json:"entries"`
}

type SitesResult struct {
	Added   int `json:"added"`
	Skipped int `json:"skipped"`
	Total   int `json:"total"`
}

func listMode(mode string) (sites.Mode, error) {
	switch sites.Mode(mode) {
	case sites.ModeOnly, sites.ModeExcept:
		return sites.Mode(mode), nil
	}
	return "", errors.New("неизвестный режим списка: " + mode)
}

func (a *App) GetSites(mode string) (SitesView, error) {
	m, err := listMode(mode)
	if err != nil {
		return SitesView{}, err
	}
	d := a.store.Snapshot()
	return SitesView{Mode: m, Entries: d.Sites(m)}, nil
}

func (a *App) SetSiteMode(mode string) (State, error) {
	m := sites.Mode(mode)
	if m != sites.ModeOff {
		if _, err := listMode(mode); err != nil {
			return a.fail(err)
		}
	}
	if err := a.store.Update(func(d *store.Data) { d.Settings.SiteMode = m }); err != nil {
		return a.fail(err)
	}
	return a.reapply()
}

func (a *App) changeSites(mode string, fn func([]sites.Entry) ([]sites.Entry, error)) (SitesResult, error) {
	m, err := listMode(mode)
	if err != nil {
		return SitesResult{}, err
	}
	var before, after int
	var fnErr error
	err = a.store.Update(func(d *store.Data) {
		current := d.Sites(m)
		before = len(current)
		next, e := fn(current)
		if e != nil {
			fnErr = e
			return
		}
		d.SetSites(m, next)
		after = len(next)
	})
	if fnErr != nil {
		return SitesResult{}, fnErr
	}
	if err != nil {
		return SitesResult{}, err
	}
	if a.store.Snapshot().Settings.SiteMode == m {
		_, _ = a.reapply()
	}
	return SitesResult{Added: after - before, Total: after}, nil
}

func (a *App) AddSites(mode, text string) (SitesResult, error) {
	var skipped int
	res, err := a.changeSites(mode, func(cur []sites.Entry) ([]sites.Entry, error) {
		entries, sk, err := sites.Parse([]byte(text))
		skipped = sk
		if err != nil {
			return nil, errors.New("не похоже на сайт или IP")
		}
		return sites.Merge(cur, entries), nil
	})
	res.Skipped = skipped
	return res, err
}

func (a *App) RemoveSites(mode string, hostnames []string) (SitesResult, error) {
	return a.changeSites(mode, func(cur []sites.Entry) ([]sites.Entry, error) {
		return sites.Remove(cur, hostnames), nil
	})
}

func (a *App) ClearSites(mode string) (SitesResult, error) {
	return a.changeSites(mode, func([]sites.Entry) ([]sites.Entry, error) { return nil, nil })
}

func (a *App) ImportSites(mode string, replace bool) (SitesResult, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Импорт списка сайтов",
		Filters: []runtime.FileFilter{
			{DisplayName: "Список сайтов (*.json, *.txt)", Pattern: "*.json;*.txt"},
			{DisplayName: "Все файлы", Pattern: "*.*"},
		},
	})
	if err != nil || path == "" {
		return SitesResult{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return SitesResult{}, err
	}
	var skipped int
	res, err := a.changeSites(mode, func(cur []sites.Entry) ([]sites.Entry, error) {
		entries, sk, err := sites.Parse(data)
		skipped = sk
		if err != nil {
			return nil, err
		}
		if replace {
			return entries, nil
		}
		return sites.Merge(cur, entries), nil
	})
	res.Skipped = skipped
	return res, err
}

func (a *App) ExportSites(mode string) (string, error) {
	m, err := listMode(mode)
	if err != nil {
		return "", err
	}
	d := a.store.Snapshot()
	list := d.Sites(m)
	if len(list) == 0 {
		return "", errors.New("список пуст")
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Экспорт списка сайтов",
		DefaultFilename: fmt.Sprintf("redshift_sites_%s_%s.json", m, time.Now().Format("2006-01-02")),
		Filters:         []runtime.FileFilter{{DisplayName: "JSON (*.json)", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	return path, os.WriteFile(path, sites.Export(list), 0o644)
}

func (a *App) reapply() (State, error) {
	if a.core.Running() {
		return a.Connect()
	}
	a.emit()
	return a.GetState(), nil
}
