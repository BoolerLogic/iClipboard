package server

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"iclipboard/internal/clipboard"
	"iclipboard/internal/config"
	"iclipboard/internal/content"
	"iclipboard/internal/history"
	"iclipboard/internal/notifications"
	"iclipboard/internal/shortcuts"
)

type memoryClipboard struct {
	mu   sync.Mutex
	item content.Item
	err  error
}

func TestSetupAndClipboardEndpointsNeedNoAuthentication(t *testing.T) {
	f := setup(t)
	f.api.Shortcuts = shortcuts.New(t.TempDir())
	for _, path := range []string{"/setup", "/v1/clipboard", "/v1/history"} {
		req := httptest.NewRequest("GET", path, nil)
		w := httptest.NewRecorder()
		f.handler.ServeHTTP(w, req)
		expected := 200
		if path == "/setup" {
			expected = 200
		}
		if w.Code != expected {
			t.Fatal(path, w.Code)
		}
		if path == "/setup" && strings.Contains(w.Body.String(), "hola 世界") {
			t.Fatal("secret leaked")
		}
	}
}

func TestEndpointNotificationsContainStatusButNoQuery(t *testing.T) {
	f := setup(t)
	var events []notifications.Event
	f.api.OnEvent = func(event notifications.Event) { events = append(events, event) }
	w := f.request("GET", "/v1/health?ignored=private-value", "", nil)
	if w.Code != 200 || len(events) != 1 || events[0].Path != "/v1/health" || events[0].Status != 200 {
		t.Fatal(events)
	}
	request := httptest.NewRequest("GET", "/v1/unknown", nil)
	w = httptest.NewRecorder()
	f.handler.ServeHTTP(w, request)
	if w.Code != 404 || events[len(events)-1].Status != 404 {
		t.Fatal("failed request notification missing", events)
	}
}

func (m *memoryClipboard) Read(context.Context) (content.Item, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return content.Item{}, m.err
	}
	return m.item, nil
}
func (m *memoryClipboard) Write(_ context.Context, i content.Item) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.item = i
	return m.err
}

type fixture struct {
	api     *API
	handler http.Handler
	clip    *memoryClipboard
	cfg     config.Config
}

func setup(t *testing.T) fixture {
	t.Helper()
	c := config.Default()
	c.DownloadDir = t.TempDir()
	c.RequestsPerMinute = 6000
	m := &memoryClipboard{item: content.Item{Kind: "text", MIME: "text/plain", Data: []byte("hola 世界")}}
	a := New(c, m, &history.History{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	return fixture{a, a.Handler(), m, c}
}
func (f fixture) request(method, path, mime string, data []byte) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, bytes.NewReader(data))
	if mime != "" {
		r.Header.Set("Content-Type", mime)
	}
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	return w
}
func TestBrowserIsolationRemainsEnabled(t *testing.T) {
	f := setup(t)
	r := httptest.NewRequest("GET", "/v1/clipboard", nil)
	r.Header.Set("Origin", "https://example.com")
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	if w.Code != 403 || strings.Contains(w.Body.String(), "hola") {
		t.Fatal(w.Code, w.Body.String())
	}
}
func TestClipboardRoundTrip(t *testing.T) {
	f := setup(t)
	w := f.request("POST", "/v1/clipboard", "text/plain", []byte("texto 日本語"))
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	w = f.request("GET", "/v1/clipboard", "", nil)
	if w.Code != 200 || w.Body.String() != "texto 日本語" {
		t.Fatal(w.Body.String())
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("missing no-store")
	}
	w = f.request("GET", "/v1/clipboard?format=json", "", nil)
	var p struct{ Kind, Encoding, Data string }
	_ = json.Unmarshal(w.Body.Bytes(), &p)
	if p.Kind != "text" || p.Encoding != "utf8" {
		t.Fatal(w.Body.String())
	}
	if len(f.api.history.List()) != 3 {
		t.Fatal("missing history")
	}
	latest := f.api.history.List()[0]
	restored, err := f.api.history.Get(latest.ID)
	if err != nil || string(restored.Data) != p.Data {
		t.Fatal("transfer content not retained", err)
	}
	w = f.request("GET", "/v1/history", "", nil)
	if w.Code != 200 || strings.Contains(w.Body.String(), p.Data) || strings.Contains(w.Body.String(), "preview") || strings.Contains(w.Body.String(), "thumbnail") {
		t.Fatal("history API exposed content", w.Body.String())
	}
}
func TestBase64ImageAndDownload(t *testing.T) {
	f := setup(t)
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2)))
	p := payload{Encoding: "base64", Data: base64.StdEncoding.EncodeToString(b.Bytes())}
	body, _ := json.Marshal(p)
	w := f.request("POST", "/v1/clipboard", "application/json", body)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	w = f.request("GET", "/v1/clipboard/file", "", nil)
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" || !strings.Contains(w.Header().Get("Content-Disposition"), "clipboard.png") {
		t.Fatal(w.Body.String())
	}
	if _, err := png.Decode(w.Body); err != nil {
		t.Fatal(err)
	}
	rows := f.api.history.List()
	item, err := f.api.history.Get(rows[0].ID)
	if err != nil || !bytes.Equal(item.Data, b.Bytes()) || len(rows[0].Thumbnail) == 0 {
		t.Fatal("image not recoverable from history", err)
	}
}
func TestFileUploadUsesServerGeneratedName(t *testing.T) {
	f := setup(t)
	w := f.request("POST", "/v1/files?filename=../../oops.txt", "text/plain", []byte("secreto"))
	if w.Code != 201 {
		t.Fatal(w.Body.String())
	}
	entries, err := os.ReadDir(f.cfg.DownloadDir)
	if err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
	if !strings.HasPrefix(entries[0].Name(), "iclipboard-") || filepath.Ext(entries[0].Name()) != ".txt" {
		t.Fatal(entries[0].Name())
	}
	b, err := os.ReadFile(filepath.Join(f.cfg.DownloadDir, entries[0].Name()))
	if err != nil || string(b) != "secreto" {
		t.Fatal(err)
	}
}
func TestLimitsAndMalformedInput(t *testing.T) {
	f := setup(t)
	f.api.cfg.MaxBytes = 1024
	for _, tc := range []struct {
		mime, body string
		status     int
	}{
		{"text/plain", strings.Repeat("x", 1025), 413},
		{"application/json", `{"encoding":"base64","data":"!!!"}`, 400},
		{"application/json", `{"encoding":"utf8","data":"ok","unknown":true}`, 400},
		{"application/json", `{"encoding":"utf8","data":"ok"} {}`, 400},
		{"image/png", "fake", 415},
	} {
		w := f.request("POST", "/v1/clipboard", tc.mime, []byte(tc.body))
		if w.Code != tc.status {
			t.Fatalf("%s: %d %s", tc.mime, w.Code, w.Body.String())
		}
	}
}
func TestRateLimitAndSensitiveClipboard(t *testing.T) {
	f := setup(t)
	f.api.cfg.RequestsPerMinute = 1
	w := f.request("GET", "/v1/health", "", nil)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	w = f.request("GET", "/v1/health", "", nil)
	if w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Fatal(w.Code)
	}
	f = setup(t)
	f.clip.err = clipboard.ErrSensitive
	w = f.request("GET", "/v1/clipboard", "", nil)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
func TestConcurrentTransfersBoundHistory(t *testing.T) {
	f := setup(t)
	var wg sync.WaitGroup
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := f.request("POST", "/v1/clipboard", "text/plain", []byte("hello"))
			if w.Code != 200 && w.Code != 503 {
				t.Errorf("status %d", w.Code)
			}
		}()
	}
	wg.Wait()
	if n := len(f.api.history.List()); n > 10 || n < 1 {
		t.Fatal(n)
	}
}
