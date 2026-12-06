package app

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"iclipboard/internal/autostart"
	"iclipboard/internal/clipboard"
	"iclipboard/internal/config"
	"iclipboard/internal/instance"
	"iclipboard/internal/logging"
	"iclipboard/internal/service"
	"iclipboard/internal/shortcuts"
)

type App struct {
	closed        bool
	mu            sync.Mutex
	cfg           config.Config
	Path          string
	Manager       *service.Manager
	lock          *instance.Lock
	logFile       *logging.Writer
	SkipAutostart bool
}

func Open(path string, skipAutostart bool, debugMode ...bool) (*App, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	lock, err := instance.Acquire(path)
	if err != nil {
		return nil, err
	}
	c, err := config.Load(path)
	if err != nil {
		_ = lock.Close()
		return nil, err
	}
	clip, err := clipboard.New()
	if err != nil {
		_ = lock.Close()
		return nil, err
	}
	// Rotate throughout the session so diagnostics cannot grow indefinitely.
	logPath := filepath.Join(filepath.Dir(path), "iclipboard.log")
	f, err := logging.Open(logPath, 2<<20)
	if err != nil {
		_ = lock.Close()
		return nil, err
	}
	a := &App{cfg: c, Path: path, lock: lock, logFile: f, SkipAutostart: skipAutostart}
	var logger *slog.Logger
	if len(debugMode) > 0 && debugMode[0] {
		logger = slog.New(slog.NewTextHandler(io.MultiWriter(f, os.Stderr), &slog.HandlerOptions{Level: slog.LevelDebug}))
	} else {
		logger = slog.New(slog.NewJSONHandler(f, nil))
	}
	a.Manager = service.New(clip, logger)
	a.Manager.Shortcuts = shortcuts.New("")
	a.Manager.ConfigureNotifications(c.Notifications)
	if err = config.Save(path, c); err != nil {
		a.Close()
		return nil, err
	}
	return a, nil
}

func (a *App) Config() config.Config {
	a.mu.Lock()
	defer a.mu.Unlock()
	c := a.cfg
	return c
}

// SetLanguage saves a presentation preference without restarting the HTTP server.
func (a *App) SetLanguage(language string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return errors.New("iClipboard se está cerrando")
	}
	c := a.cfg
	c.Language = language
	if err := config.Save(a.Path, c); err != nil {
		return err
	}
	a.cfg = c
	return nil
}
func (a *App) RestoreHistory(id uint64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return errors.New("iClipboard se está cerrando")
	}
	item, err := a.Manager.History.Get(id)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return a.Manager.RestoreClipboard(ctx, item)
}

// Apply serializes configuration changes and restores the previous listener on failure.
func (a *App) Apply(c config.Config) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return errors.New("iClipboard se está cerrando")
	}
	if err := c.Validate(); err != nil {
		return err
	}
	old := a.cfg
	running := a.Manager.State().Running
	if running {
		if err := a.Manager.Stop(); err != nil {
			return err
		}
		if err := a.Manager.Start(c); err != nil {
			restore := a.Manager.Start(old)
			return errors.Join(err, restore)
		}
	}
	if err := config.Save(a.Path, c); err != nil {
		if running {
			_ = a.Manager.Stop()
			_ = a.Manager.Start(old)
		}
		return err
	}
	if !a.SkipAutostart {
		if err := autostart.Set(c.AutoStart, a.Path); err != nil {
			_ = config.Save(a.Path, old)
			if running {
				_ = a.Manager.Stop()
				_ = a.Manager.Start(old)
			}
			return err
		}
	}
	a.Manager.ConfigureNotifications(c.Notifications)
	a.cfg = c
	return nil
}

func (a *App) SyncAutostart() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return errors.New("iClipboard se está cerrando")
	}
	if a.SkipAutostart {
		return nil
	}
	return autostart.Set(a.cfg.AutoStart, a.Path)
}
func (a *App) Start() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return errors.New("iClipboard se está cerrando")
	}
	return a.Manager.Start(a.cfg)
}
func (a *App) Stop() error { a.mu.Lock(); defer a.mu.Unlock(); return a.Manager.Stop() }
func (a *App) Close() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return
	}
	a.closed = true
	if a.Manager != nil {
		_ = a.Manager.Stop()
	}
	if a.logFile != nil {
		_ = a.logFile.Close()
	}
	if a.lock != nil {
		_ = a.lock.Close()
	}
}
