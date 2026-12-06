package app

import (
	"context"
	"io"
	"log/slog"
	"net"
	"path/filepath"
	"testing"

	"iclipboard/internal/config"
	"iclipboard/internal/content"
	"iclipboard/internal/history"
	"iclipboard/internal/service"
)

type testClipboard struct{}

func (testClipboard) Read(context.Context) (content.Item, error) {
	return content.Item{Kind: "text", MIME: "text/plain", Data: []byte("test")}, nil
}

type recordingClipboard struct{ item content.Item }

func (c *recordingClipboard) Read(context.Context) (content.Item, error) { return c.item, nil }
func (c *recordingClipboard) Write(_ context.Context, item content.Item) error {
	c.item = item
	return nil
}

func TestRestoreHistoryWorksWhilePausedAndRejectsClearedContent(t *testing.T) {
	clip := &recordingClipboard{}
	a := &App{Manager: service.New(clip, slog.New(slog.NewTextHandler(io.Discard, nil)))}
	item := content.Item{Kind: "text", MIME: "text/plain", Data: []byte("Recuperar 🍎")}
	a.Manager.History.Add(history.Entry{Kind: item.Kind}, item)
	id := a.Manager.History.List()[0].ID
	if err := a.RestoreHistory(id); err != nil {
		t.Fatal(err)
	}
	if string(clip.item.Data) != string(item.Data) {
		t.Fatal("restored wrong clipboard")
	}
	a.Manager.History.Clear()
	if err := a.RestoreHistory(id); err == nil {
		t.Fatal("restored cleared content")
	}
	a.Close()
	if err := a.RestoreHistory(id); err == nil {
		t.Fatal("restored after exit")
	}
}

func TestLanguageIsSavedWithoutChangingConnectionSettings(t *testing.T) {
	cfg := config.Default()
	cfg.AutoStart = false
	cfg.MDNS = false
	a := &App{cfg: cfg, Path: filepath.Join(t.TempDir(), "config.json")}
	if err := a.SetLanguage("en"); err != nil {
		t.Fatal(err)
	}
	saved, err := config.Load(a.Path)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Language = "en"
	if saved != cfg || a.Config() != cfg {
		t.Fatal("language change lost other settings")
	}
	if err = a.SetLanguage("fr"); err == nil {
		t.Fatal("unsupported language accepted")
	}
	if a.Config() != cfg {
		t.Fatal("invalid language changed settings")
	}
}
func (testClipboard) Write(context.Context, content.Item) error { return nil }
func TestApplyRestoresListenerOnFailure(t *testing.T) {
	c := config.Default()
	c.ListenHost = "127.0.0.1"
	c.MDNS = false
	c.AutoStart = false
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	c.Port = probe.Addr().(*net.TCPAddr).Port
	_ = probe.Close()
	a := &App{cfg: c, Path: filepath.Join(t.TempDir(), "config.json"), SkipAutostart: true, Manager: service.New(testClipboard{}, slog.New(slog.NewTextHandler(io.Discard, nil)))}
	if err = config.Save(a.Path, c); err != nil {
		t.Fatal(err)
	}
	if err = a.Manager.Start(c); err != nil {
		t.Fatal(err)
	}
	defer a.Manager.Stop()
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	change := c
	change.Port = occupied.Addr().(*net.TCPAddr).Port
	if err = a.Apply(change); err == nil {
		t.Fatal("accepted occupied port")
	}
	if !a.Manager.State().Running || a.Config().Port != c.Port {
		t.Fatal("previous configuration not restored")
	}
	// Saving to an existing directory must also restore the previous server.
	a.Path = t.TempDir()
	change = c
	change.RequestsPerMinute++
	if err = a.Apply(change); err == nil {
		t.Fatal("accepted a directory as config file")
	}
	if !a.Manager.State().Running || a.Config().RequestsPerMinute != c.RequestsPerMinute {
		t.Fatal("save failure lost old configuration")
	}
}
