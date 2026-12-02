package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"redshift/internal/store"
	"redshift/internal/sub"
)

const (
	updateCheckEvery = 6 * time.Hour
	updateFirstDelay = 15 * time.Second
	maxInstallerSize = 200 << 20
)

// updateURL is a variable so tests can point it at a local server.
var updateURL = updateURLDefault

type UpdateInfo struct {
	Available bool   `json:"available"`
	Version   string `json:"version"`
	URL       string `json:"url"`
	SHA256    string `json:"sha256"`
	Size      int64  `json:"size"`
	Changelog string `json:"changelog"`
}

type updater struct {
	mu         sync.Mutex
	latest     UpdateInfo
	installing bool
}

func (a *App) updateLoop() {
	time.Sleep(updateFirstDelay)
	for {
		if info, err := a.CheckUpdate(); err == nil && info.Available && a.ctx != nil {
			runtime.EventsEmit(a.ctx, "update", info)
		}
		time.Sleep(updateCheckEvery)
	}
}

func (a *App) CheckUpdate() (UpdateInfo, error) {
	info, err := fetchManifest(func() *http.Client { return a.tunnelClient(20 * time.Second) })
	if err != nil {
		return info, err
	}
	a.upd.mu.Lock()
	a.upd.latest = info
	a.upd.mu.Unlock()
	return info, nil
}

// fetchManifest reads the Windows entry of latest.json, directly first and
// then through the tunnel (via may return nil when disconnected).
func fetchManifest(via func() *http.Client) (UpdateInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	direct := &http.Client{Timeout: 15 * time.Second}
	body, _, status, err := sub.GetDirectThenVia(ctx, direct, via, updateURL, "RedShift-Desktop/"+Version)
	if err != nil {
		return UpdateInfo{}, fmt.Errorf("сервер обновлений недоступен: %w", err)
	}
	if status != http.StatusOK {
		return UpdateInfo{}, fmt.Errorf("сервер обновлений ответил HTTP %d", status)
	}
	var manifest struct {
		Windows *UpdateInfo `json:"windows"`
	}
	if err := json.Unmarshal(body, &manifest); err != nil {
		return UpdateInfo{}, err
	}
	if manifest.Windows == nil || manifest.Windows.URL == "" {
		return UpdateInfo{Version: Version}, nil
	}
	info := *manifest.Windows
	info.Available = newer(info.Version, Version)
	return info, nil
}

func trustedDownload(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" {
		return errors.New("адрес обновления должен быть https")
	}
	host := strings.ToLower(u.Hostname())
	if host != "redpillcloud.ru" && !strings.HasSuffix(host, ".redpillcloud.ru") {
		return errors.New("обновление можно скачивать только с redpillcloud.ru")
	}
	return nil
}

func (a *App) InstallUpdate() error {
	a.upd.mu.Lock()
	if a.upd.installing {
		a.upd.mu.Unlock()
		return errors.New("обновление уже устанавливается")
	}
	a.upd.installing = true
	a.upd.mu.Unlock()
	defer func() {
		a.upd.mu.Lock()
		a.upd.installing = false
		a.upd.mu.Unlock()
	}()

	info, err := a.CheckUpdate()
	if err != nil {
		return err
	}
	if !info.Available {
		return errors.New("у вас уже последняя версия")
	}
	if err := trustedDownload(info.URL); err != nil {
		return err
	}
	if len(info.SHA256) != 64 {
		return errors.New("в манифесте нет контрольной суммы sha256 — установка отменена")
	}
	var path string
	direct := &http.Client{Timeout: 15 * time.Minute}
	for attempt := 0; attempt < 6; attempt++ {
		client := direct
		if attempt >= 3 {
			if t := a.tunnelClient(15 * time.Minute); t != nil {
				client = t
			}
		}
		if path, err = a.downloadInstaller(info, client); err == nil || strings.Contains(err.Error(), "контрольная сумма") {
			break
		}
		log.Printf("update: download attempt %d failed: %v", attempt+1, err)
		time.Sleep(time.Duration(attempt+1) * time.Second)
	}
	if err != nil {
		return err
	}

	if se, ok := a.eng.(interface {
		Update(UpdateInfo, string) error
	}); ok {
		return a.installViaService(se, info, path)
	}
	resume := a.eng.Running()
	if a.store != nil {
		_ = a.store.Update(func(d *store.Data) {
			d.ResumeAfterUpdate = resume
			d.PendingUpdate = info.Version
		})
	}
	a.progress("install", 100)
	_ = a.eng.Stop()
	if err := exec.Command(path, "/S").Start(); err != nil {
		if a.store != nil {
			_ = a.store.Update(func(d *store.Data) {
				d.ResumeAfterUpdate = false
				d.PendingUpdate = ""
			})
		}
		return fmt.Errorf("не удалось запустить установщик: %w", err)
	}
	go func() {
		time.Sleep(500 * time.Millisecond)
		a.quit()
	}()
	return nil
}

func (a *App) progress(stage string, percent int) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "update-progress", map[string]any{"stage": stage, "percent": percent})
	}
}

func (a *App) downloadInstaller(info UpdateInfo, client *http.Client) (string, error) {
	dir := filepath.Join(os.TempDir(), "RedShift-update")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, fmt.Sprintf("RedShift-Setup-%s.exe", strings.Trim(info.Version, " /\\.")))
	if ok, _ := fileHasHash(path, info.SHA256); ok {
		return path, nil
	}
	// A partial download left by a dropped connection is resumed with an
	// HTTP Range request; the hash is rebuilt over the bytes already on disk.
	tmp := path + ".part"
	h := sha256.New()
	var done int64
	if st, err := os.Stat(tmp); err == nil && st.Size() > 0 && st.Size() < maxInstallerSize {
		if pf, err := os.Open(tmp); err == nil {
			done, _ = io.Copy(h, pf)
			pf.Close()
		}
	}
	req, err := http.NewRequest(http.MethodGet, info.URL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "RedShift-Desktop/"+Version)
	if done > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", done))
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("не удалось скачать обновление: %w", err)
	}
	defer resp.Body.Close()
	var f *os.File
	switch {
	case done > 0 && resp.StatusCode == http.StatusPartialContent:
		log.Printf("update: resuming download at %d bytes", done)
		f, err = os.OpenFile(tmp, os.O_WRONLY|os.O_APPEND, 0o600)
	case resp.StatusCode == http.StatusOK:
		h.Reset()
		done = 0
		f, err = os.Create(tmp)
	case resp.StatusCode == http.StatusRequestedRangeNotSatisfiable:
		os.Remove(tmp) // the part is complete or stale: start over next attempt
		return "", errors.New("скачивание обновления: HTTP 416, начнём заново")
	default:
		return "", fmt.Errorf("скачивание обновления: HTTP %d", resp.StatusCode)
	}
	if err != nil {
		return "", err
	}
	total := info.Size
	if total <= 0 && resp.ContentLength > 0 {
		total = done + resp.ContentLength
	}
	last := -1
	buf := make([]byte, 256<<10)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, err := f.Write(buf[:n]); err != nil {
				f.Close()
				return "", err
			}
			h.Write(buf[:n])
			done += int64(n)
			if done > maxInstallerSize {
				f.Close()
				os.Remove(tmp)
				return "", errors.New("файл обновления слишком большой")
			}
			if total > 0 {
				if p := int(done * 100 / total); p != last {
					last = p
					a.progress("download", p)
				}
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close() // keep the part: the next attempt resumes from here
			return "", fmt.Errorf("обрыв при скачивании: %w", rerr)
		}
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, info.SHA256) {
		os.Remove(tmp)
		return "", errors.New("контрольная сумма не совпала — файл повреждён или подменён, установка отменена")
	}
	_ = os.Remove(path)
	if err := os.Rename(tmp, path); err != nil {
		return "", err
	}
	return path, nil
}

func fileHasHash(path, want string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return false, err
	}
	return strings.EqualFold(hex.EncodeToString(h.Sum(nil)), want), nil
}

func (a *App) resumeAfterUpdate() {
	if a.store == nil || !a.store.Snapshot().ResumeAfterUpdate {
		return
	}
	_ = a.store.Update(func(d *store.Data) { d.ResumeAfterUpdate = false })
	_, _ = a.Connect()
}

// checkUpdateOutcome runs at startup after an in-app update: the installer
// relaunches whatever RedShift.exe ended up on disk, so a version mismatch
// means the new files were not written.
func (a *App) checkUpdateOutcome() {
	if a.store == nil {
		return
	}
	want := a.store.Snapshot().PendingUpdate
	if want == "" {
		return
	}
	_ = a.store.Update(func(d *store.Data) { d.PendingUpdate = "" })
	if want == Version {
		log.Printf("update: now running %s", Version)
		return
	}
	log.Printf("update: FAILED, expected %s but running %s", want, Version)
	a.mu.Lock()
	a.lastErr = fmt.Sprintf("обновление до %s не установилось (запущена %s). Скачайте установщик с redpillcloud.ru/app или попробуйте ещё раз", want, Version)
	a.mu.Unlock()
}

func removeOldExecutable() {
	if p := selfPath(); p != "" {
		_ = os.Remove(p + ".old")
	}
}

// installViaService hands the verified installer to the RedShift service,
// which runs it as SYSTEM (no UAC prompt) and restores the tunnel itself.
// The window waits for the new service to answer, then restarts into the
// new version.
func (a *App) installViaService(se interface {
	Update(UpdateInfo, string) error
}, info UpdateInfo, path string) error {
	_ = a.store.Update(func(d *store.Data) {
		d.ResumeAfterUpdate = false
		d.PendingUpdate = info.Version
	})
	a.progress("install", 100)
	a.stopHealth()
	if err := se.Update(info, path); err != nil {
		_ = a.store.Update(func(d *store.Data) { d.PendingUpdate = "" })
		if a.eng.Running() {
			a.mu.Lock()
			id := a.activeID
			a.mu.Unlock()
			a.startHealth(id)
		}
		return err
	}
	log.Printf("update: service is installing %s", info.Version)
	a.mu.Lock()
	a.updating = true
	a.mu.Unlock()
	go func() {
		deadline := time.Now().Add(3 * time.Minute)
		for time.Now().Before(deadline) {
			time.Sleep(2 * time.Second)
			if st := a.eng.Status(); st.Version == info.Version {
				log.Printf("update: service %s is up, restarting the window", st.Version)
				break
			}
		}
		relaunchAfterExit(filepath.Join(filepath.Dir(a.exePath), "RedShift.exe"))
		a.quit()
	}()
	return nil
}
