// Package service owns the listener independently from the graphical window.
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/grandcat/zeroconf"
	"iclipboard/internal/clipboard"
	"iclipboard/internal/config"
	"iclipboard/internal/content"
	"iclipboard/internal/discovery"
	"iclipboard/internal/history"
	"iclipboard/internal/notifications"
	"iclipboard/internal/server"
	"iclipboard/internal/shortcuts"
)

type State struct {
	Running bool
	Address string
	Warning string
	Error   string
}

func (m *Manager) RestoreClipboard(ctx context.Context, item content.Item) error {
	if err := m.clip.Write(ctx, item); err != nil {
		return err
	}
	m.emit(notifications.Event{Action: "clipboard.restore", Kind: item.Kind})
	return nil
}

type Manager struct {
	notifyMu   sync.RWMutex
	notify     func(notifications.Event)
	notifyMode atomic.Value
	Shortcuts  *shortcuts.Store
	op         sync.Mutex
	mu         sync.RWMutex
	state      State
	server     *http.Server
	listener   net.Listener
	mdns       *zeroconf.Server
	mdnsCancel context.CancelFunc
	clip       clipboard.Backend
	History    *history.History
	log        *slog.Logger
}

func New(clip clipboard.Backend, log *slog.Logger) *Manager {
	return &Manager{Shortcuts: shortcuts.New(""), clip: clip, History: &history.History{}, log: log}
}
func (m *Manager) State() State { m.mu.RLock(); defer m.mu.RUnlock(); return m.state }

func (m *Manager) Start(c config.Config) error {
	m.op.Lock()
	defer m.op.Unlock()
	if err := c.Validate(); err != nil {
		m.mu.Lock()
		m.state = State{Error: err.Error()}
		m.mu.Unlock()
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.server != nil {
		return errors.New("el servidor ya está iniciado")
	}
	address := net.JoinHostPort(c.ListenHost, fmt.Sprint(c.Port))
	network := "tcp"
	if net.ParseIP(c.ListenHost).To4() != nil {
		network = "tcp4"
	}
	listener, err := net.Listen(network, address)
	if err != nil {
		startErr := fmt.Errorf("no se puede escuchar en %s: %w", address, err)
		m.state = State{Address: address, Error: startErr.Error()}
		return startErr
	}
	api := server.New(c, m.clip, m.History, m.log)
	m.ConfigureNotifications(c.Notifications)
	api.OnEvent = m.emit
	api.Shortcuts = m.Shortcuts
	s := &http.Server{Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	m.server = s
	m.listener = listener
	m.state = State{Running: true, Address: address}
	if c.MDNS {
		m.mdns, err = discovery.Advertise(c)
		if err != nil {
			m.state.Warning = err.Error()
			m.log.Warn("mdns unavailable", "error", err)
		}
		if net.ParseIP(c.ListenHost).IsUnspecified() {
			ctx, cancel := context.WithCancel(context.Background())
			m.mdnsCancel = cancel
			go m.watchMDNS(ctx, s, c)
		}
	}
	go func() {
		err := s.Serve(listener)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			m.mu.Lock()
			if m.server == s {
				m.state.Running = false
				m.state.Error = err.Error()
				m.server = nil
				m.listener = nil
				if m.mdns != nil {
					m.mdns.Shutdown()
					m.mdns = nil
				}
			}
			m.mu.Unlock()
			m.log.Error("http listener stopped", "error", err)
		}
	}()
	m.log.Info("server started", "address", address)
	return nil
}

func (m *Manager) Stop() error {
	m.op.Lock()
	defer m.op.Unlock()
	m.mu.Lock()
	s := m.server
	listener := m.listener
	mdns := m.mdns
	if m.mdnsCancel != nil {
		m.mdnsCancel()
		m.mdnsCancel = nil
	}
	m.server = nil
	m.listener = nil
	m.mdns = nil
	m.state = State{}
	m.mu.Unlock()
	// Shutdown only closes listeners already registered by Serve. Stop may run
	// before the Serve goroutine starts, so release our bound socket as well.
	if listener != nil {
		defer listener.Close()
	}
	if mdns != nil {
		mdns.Shutdown()
	}
	if s == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := s.Shutdown(ctx)
	if err != nil {
		_ = s.Close()
	}
	m.log.Info("server stopped")
	return err
}
