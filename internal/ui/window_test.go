package ui

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"iclipboard/internal/app"
	"iclipboard/internal/config"
	"iclipboard/internal/service"
)

type mainWindowSpy struct {
	fyne.Window
	shows, hides, focuses int
}

func (w *mainWindowSpy) Show()         { w.shows++ }
func (w *mainWindowSpy) Hide()         { w.hides++ }
func (w *mainWindowSpy) RequestFocus() { w.focuses++ }

func TestMainWindowActivationAndHideKeepServiceAlive(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	manager := service.New(&historyClipboard{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	cfg := config.Default()
	cfg.ListenHost, cfg.MDNS = "127.0.0.1", false
	probe, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	cfg.Port = probe.Addr().(*net.TCPAddr).Port
	_ = probe.Close()
	if err = manager.Start(cfg); err != nil {
		t.Fatal(err)
	}
	defer manager.Stop()
	main := &mainWindowSpy{Window: a.NewWindow("iClipboard")}
	tray := &mainWindowSpy{Window: a.NewWindow("tray")}
	u := &UI{a: a, w: main, tray: tray, core: &app.App{Manager: manager}}
	u.showMainWindow()
	if !u.mainVisible || main.shows != 1 || main.focuses != 1 {
		t.Fatal("main window was not shown and focused")
	}
	u.trayShown = true
	u.hideMainWindow()
	if u.mainVisible || u.trayShown || main.hides != 1 || tray.hides == 0 {
		t.Fatal("main window or tray was not hidden")
	}
	if !manager.State().Running {
		t.Fatal("hiding the window stopped the service")
	}
	response, err := (&http.Client{Transport: &http.Transport{Proxy: nil}}).Get("http://" + manager.State().Address + "/v1/health")
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != 200 {
		t.Fatal("HTTP service unavailable while hidden")
	}
	if err := u.Activate(); err != nil {
		t.Fatal(err)
	}
	if !u.mainVisible || main.shows != 2 || main.focuses != 2 {
		t.Fatal("existing-instance activation failed to restore the window")
	}
	if !manager.State().Running {
		t.Fatal("activation restarted or stopped the service")
	}
}
