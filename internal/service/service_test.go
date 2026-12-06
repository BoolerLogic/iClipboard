package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"

	"iclipboard/internal/config"
	"iclipboard/internal/content"
)

type fakeClipboard struct{}

func (fakeClipboard) Read(context.Context) (content.Item, error) {
	return content.Item{Kind: "text", MIME: "text/plain", Data: []byte("hello")}, nil
}
func (fakeClipboard) Write(context.Context, content.Item) error { return nil }
func TestLifecycleAndPortConflict(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	c := config.Default()
	c.ListenHost = "127.0.0.1"
	c.Port = l.Addr().(*net.TCPAddr).Port
	c.MDNS = false
	m := New(fakeClipboard{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err = m.Start(c); err == nil {
		t.Fatal("ignored occupied port")
	}
	_ = l.Close()
	if err = m.Start(c); err != nil {
		t.Fatal(err)
	}
	defer m.Stop()
	r, _ := http.NewRequest("GET", "http://"+m.State().Address+"/v1/health", nil)
	response, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != 200 {
		t.Fatal(response.StatusCode)
	}
	if err = m.Stop(); err != nil {
		t.Fatal(err)
	}
	if m.State().Running {
		t.Fatal("still running")
	}
	if err = m.Start(c); err != nil {
		t.Fatal("restart", err)
	}
}

// Stop must release the bound socket even before the Serve goroutine runs.
func TestStopBeforeServeReleasesPort(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	address := listener.Addr().String()
	srv := &http.Server{}
	manager := New(fakeClipboard{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	// Recreate Start's published state before Serve has registered its listener.
	manager.server = srv
	manager.listener = listener
	manager.state = State{Running: true, Address: address}

	if err := manager.Stop(); err != nil {
		t.Fatal(err)
	}
	replacement, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatalf("Stop returned while the previous port was still occupied: %v", err)
	}
	defer replacement.Close()
	if err := srv.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		t.Fatalf("late Serve returned %v, want http.ErrServerClosed", err)
	}
	if manager.State().Running {
		t.Fatal("manager still reports a running server")
	}
	if err := manager.Stop(); err != nil {
		t.Fatal("repeated Stop:", err)
	}
}

func TestDefaultListenerUsesAllIPv4Interfaces(t *testing.T) {
	available, err := net.Listen("tcp4", "0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.MDNS = false
	cfg.Port = available.Addr().(*net.TCPAddr).Port
	_ = available.Close()
	manager := New(fakeClipboard{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err := manager.Start(cfg); err != nil {
		t.Fatal(err)
	}
	defer manager.Stop()
	address := manager.listener.Addr().(*net.TCPAddr)
	if address.IP.To4() == nil || !address.IP.IsUnspecified() {
		t.Fatalf("default listener bound %s, want an IPv4 wildcard address", address)
	}
}
