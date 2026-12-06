package ui

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"iclipboard/internal/app"
	"iclipboard/internal/content"
	"iclipboard/internal/history"
	"iclipboard/internal/service"
)

type historyClipboard struct{ written chan content.Item }

func (c *historyClipboard) Read(context.Context) (content.Item, error) { return content.Item{}, nil }
func (c *historyClipboard) Write(_ context.Context, item content.Item) error {
	c.written <- item
	return nil
}

func findHistoryButton(obj fyne.CanvasObject, label string) *widget.Button {
	if b, ok := obj.(*widget.Button); ok && b.Text == label {
		return b
	}
	if c, ok := obj.(*fyne.Container); ok {
		for _, child := range c.Objects {
			if found := findHistoryButton(child, label); found != nil {
				return found
			}
		}
	}
	if w, ok := obj.(fyne.Widget); ok {
		for _, child := range test.WidgetRenderer(w).Objects() {
			if found := findHistoryButton(child, label); found != nil {
				return found
			}
		}
	}
	return nil
}

func TestHistorySelectionCopiesTheSelectedFullContent(t *testing.T) {
	SetLanguage("en")
	defer SetLanguage("es")
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(premiumTheme{})
	clip := &historyClipboard{written: make(chan content.Item, 1)}
	core := &app.App{Manager: service.New(clip, slog.New(slog.NewTextHandler(io.Discard, nil)))}
	expected := "Recuperar varias líneas 🍎\nOtra línea."
	core.Manager.History.Add(history.Entry{Kind: "text", Action: "clipboard.receive"}, content.Item{Kind: "text", MIME: "text/plain", Data: []byte(expected)})
	u := &UI{a: a, core: core, w: a.NewWindow("history test"), quit: func() {}}
	u.w.Resize(fyne.NewSize(1040, 780))
	u.build(2)
	u.w.Show()
	u.history.Select(0)
	top := u.w.Canvas().Overlays().Top()
	if top == nil {
		t.Fatal("history did not show a dialog")
	}
	copy := findHistoryButton(top, "Copy again")
	if copy == nil {
		t.Fatal("missing recovery action")
	}
	test.Tap(copy)
	select {
	case got := <-clip.written:
		if string(got.Data) != expected {
			t.Fatal("copied preview instead of full content")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("copy did not reach clipboard backend")
	}
}
