package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"redshift/internal/apps"
	"redshift/internal/sites"
	"redshift/internal/sub"
)

type Settings struct {
	Mode         string     `json:"mode"`
	BypassRussia bool       `json:"bypassRussia"`
	BlockAds     bool       `json:"blockAds"`
	SiteMode     sites.Mode `json:"siteMode"`
	AppMode      apps.Mode  `json:"appMode,omitempty"`
	AutoConnect  bool       `json:"autoConnect"`
	// AutoStart launches RedShift (minimized to the tray) at Windows logon.
	AutoStart  bool `json:"autoStart"`
	VerboseLog bool `json:"verboseLog"`
	// DisableFailover turns off automatic switching to another server when
	// the active one stops answering (on by default).
	DisableFailover bool `json:"disableFailover"`

	LegacySplitOnly    bool     `json:"splitOnly,omitempty"`
	LegacySplitDomains []string `json:"splitDomains,omitempty"`
}

func DefaultSettings() Settings {
	return Settings{Mode: "rule", BypassRussia: true, SiteMode: sites.ModeOff}
}

type Source struct {
	URL       string           `json:"url"`
	IsLink    bool             `json:"isLink"`
	Servers   []sub.Server     `json:"servers"`
	Profile   *sub.ProfileInfo `json:"profile,omitempty"`
	UpdatedAt time.Time        `json:"updatedAt"`
}

type Data struct {
	Sources    []Source `json:"sources"`
	SelectedID string   `json:"selectedId"`
	// SelectionChecked is false while SelectedID is only a default (the first
	// server of a fresh subscription); the next connect then probes servers
	// and settles on one that works on this network.
	SelectionChecked bool          `json:"selectionChecked,omitempty"`
	Settings         Settings      `json:"settings"`
	SitesOnly        []sites.Entry `json:"sitesOnly"`
	SitesExcept      []sites.Entry `json:"sitesExcept"`
	Apps             []string      `json:"apps,omitempty"`

	ResumeAfterUpdate bool   `json:"resumeAfterUpdate,omitempty"`
	PendingUpdate     string `json:"pendingUpdate,omitempty"`
}

func (d *Data) Sites(mode sites.Mode) []sites.Entry {
	if mode == sites.ModeOnly {
		return d.SitesOnly
	}
	return d.SitesExcept
}

func (d *Data) SetSites(mode sites.Mode, list []sites.Entry) {
	if mode == sites.ModeOnly {
		d.SitesOnly = list
	} else {
		d.SitesExcept = list
	}
}

func (d *Data) ActiveSites() []sites.Entry {
	switch d.Settings.SiteMode {
	case sites.ModeOnly, sites.ModeExcept:
		return d.Sites(d.Settings.SiteMode)
	}
	return nil
}

func (d *Data) migrate() {
	if d.Settings.SiteMode == "" {
		d.Settings.SiteMode = sites.ModeOff
	}
	if len(d.Settings.LegacySplitDomains) == 0 {
		d.Settings.LegacySplitOnly = false
		return
	}
	var entries []sites.Entry
	for _, raw := range d.Settings.LegacySplitDomains {
		if h, err := sites.Normalize(raw); err == nil {
			entries = append(entries, sites.Entry{Hostname: h})
		}
	}
	mode := sites.ModeExcept
	if d.Settings.LegacySplitOnly {
		mode = sites.ModeOnly
	}
	d.SetSites(mode, sites.Merge(d.Sites(mode), entries))
	if d.Settings.SiteMode == sites.ModeOff {
		d.Settings.SiteMode = mode
	}
	d.Settings.LegacySplitOnly, d.Settings.LegacySplitDomains = false, nil
}

type Store struct {
	mu   sync.Mutex
	path string
	data Data
}

func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "RedShift")
	return dir, os.MkdirAll(dir, 0o700)
}

func Open(dir string) (*Store, error) {
	s := &Store{path: filepath.Join(dir, "state.json"), data: Data{Settings: DefaultSettings()}}
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &s.data); err != nil {
		_ = os.Rename(s.path, s.path+".broken")
		s.data = Data{Settings: DefaultSettings()}
	}
	s.data.migrate()
	return s, nil
}

func (s *Store) Snapshot() Data {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, _ := json.Marshal(s.data)
	var cp Data
	_ = json.Unmarshal(raw, &cp)
	return cp
}

func (s *Store) Update(fn func(*Data)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.data)
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (d *Data) Servers() []sub.Server {
	var out []sub.Server
	for _, src := range d.Sources {
		out = append(out, src.Servers...)
	}
	return out
}

func (d *Data) Find(id string) (sub.Server, bool) {
	for _, s := range d.Servers() {
		if s.ID == id {
			return s, true
		}
	}
	return sub.Server{}, false
}

func (d *Data) Upsert(src Source) {
	for i := range d.Sources {
		if d.Sources[i].URL == src.URL {
			d.Sources[i] = src
			d.ensureSelection()
			return
		}
	}
	d.Sources = append(d.Sources, src)
	d.ensureSelection()
}

func (d *Data) Remove(url string) {
	out := d.Sources[:0]
	for _, src := range d.Sources {
		if src.URL != url {
			out = append(out, src)
		}
	}
	d.Sources = out
	d.ensureSelection()
}

func (d *Data) ensureSelection() {
	if _, ok := d.Find(d.SelectedID); ok {
		return
	}
	d.SelectedID = ""
	d.SelectionChecked = false
	if all := d.Servers(); len(all) > 0 {
		d.SelectedID = all[0].ID
	}
}
