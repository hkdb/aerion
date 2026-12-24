package app

import (
	"context"
	"path/filepath"
	"sync"

	"github.com/hkdb/aerion/internal/logging"
	"github.com/hkdb/aerion/internal/themes"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// customThemeCache holds the accepted set from the last scan so the frontend's
// startup call does not read the directory a second time. The watcher is the
// only writer; nothing is read again until the directory actually changes.
type customThemeCache struct {
	mu       sync.RWMutex
	list     []themes.Theme
	rejected []themes.Rejection // from the startup scan; the frontend fetches these once mounted
}

func (c *customThemeCache) get() []themes.Theme {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.list
}

func (c *customThemeCache) set(list []themes.Theme) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.list = list
}

func (c *customThemeCache) setRejected(r []themes.Rejection) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rejected = r
}

func (c *customThemeCache) takeRejected() []themes.Rejection {
	c.mu.Lock()
	defer c.mu.Unlock()
	r := c.rejected
	c.rejected = nil
	return r
}

// Custom themes: palette files in <config>/themes/ become picker entries
// ("custom/<name>") and live-reload. See docs/THEMES.md. The watcher runs in
// the main process only; composers receive the accepted set over IPC.

// themesDir returns the user themes directory inside the config directory.
func themesDir(configDir string) string {
	return filepath.Join(configDir, themes.DirName)
}

// ListCustomThemes returns the accepted user themes from the cache filled by
// the watcher's initial scan. Rejections are reported through the watcher
// (log + "theme:custom-theme-rejected"), not here.
func (a *App) ListCustomThemes() ([]themes.Theme, error) {
	return a.customThemes.get(), nil
}

// TakeCustomThemeRejections returns, once, the files the startup scan
// rejected. The main window was not mounted when that scan ran, so the
// frontend calls this after mount and shows the same toast a live edit gets.
func (a *App) TakeCustomThemeRejections() []themes.Rejection {
	return a.customThemes.takeRejected()
}

// initCustomThemesWatcher creates the themes directory when missing and
// forwards changes to the main frontend and to detached composers. Must run
// after initIPC so the broadcast has a server to use.
func (a *App) initCustomThemesWatcher(ctx context.Context) {
	log := logging.WithComponent("app.themes")

	dir := themesDir(a.paths.Config)
	watcher, err := themes.NewWatcher(dir)
	if err != nil {
		log.Warn().Err(err).Msg("Custom themes watcher not available")
		return
	}

	// One scan at startup fills the cache the frontend reads. Files that are
	// already broken are logged now and handed to the frontend after mount
	// via TakeCustomThemeRejections (it is not listening yet at this point).
	list, rejected := themes.Scan(dir)
	a.customThemes.set(list)
	a.customThemes.setRejected(rejected)
	for _, r := range rejected {
		log.Warn().Str("file", r.File).Str("reason", r.Reason).Msg("Custom theme rejected")
	}

	go func() {
		defer recoverPanic("app.themes", "custom themes watcher")
		watcher.Run(ctx,
			func(list []themes.Theme) {
				a.customThemes.set(list)
				log.Info().Int("count", len(list)).Msg("Custom themes reloaded")
				wailsRuntime.EventsEmit(a.ctx, "theme:custom-themes-changed", list)
				a.BroadcastCustomThemesChange(list)
			},
			func(r themes.Rejection) {
				log.Warn().Str("file", r.File).Str("reason", r.Reason).Msg("Custom theme rejected")
				wailsRuntime.EventsEmit(a.ctx, "theme:custom-theme-rejected", r)
			},
			func(err error) {
				log.Warn().Err(err).Msg("Custom themes watcher error")
			})
	}()

	log.Debug().Str("dir", dir).Msg("Custom themes watcher initialized")
}
