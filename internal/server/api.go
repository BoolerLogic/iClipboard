package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"iclipboard/internal/clipboard"
	"iclipboard/internal/config"
	"iclipboard/internal/content"
	"iclipboard/internal/history"
	"iclipboard/internal/notifications"
	"iclipboard/internal/openfolder"
	"iclipboard/internal/shortcuts"
	"iclipboard/internal/storage"
)

type API struct {
	OnEvent   func(notifications.Event)
	Shortcuts *shortcuts.Store
	cfg       config.Config
	clip      clipboard.Backend
	history   *history.History
	log       *slog.Logger
	mu        sync.Mutex
	buckets   map[string]bucket
	slots     chan struct{}
}
type bucket struct {
	start time.Time
	count int
}
type payload struct {
	Encoding string `json:"encoding"`
	MIME     string `json:"mime"`
	Data     string `json:"data"`
}

func New(c config.Config, clip clipboard.Backend, h *history.History, log *slog.Logger) *API {
	return &API{Shortcuts: shortcuts.New(""), cfg: c, clip: clip, history: h, log: log, buckets: map[string]bucket{}, slots: make(chan struct{}, 2)}
}

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, map[string]any{"status": "ok", "api_version": 1})
	})
	mux.HandleFunc("GET /v1/clipboard", a.getClipboard)
	mux.HandleFunc("GET /v1/clipboard/file", a.getClipboard)
	mux.HandleFunc("POST /v1/clipboard", a.putClipboard)
	mux.HandleFunc("PUT /v1/clipboard", a.putClipboard)
	mux.HandleFunc("POST /v1/files", a.saveFile)
	mux.HandleFunc("GET /v1/history", func(w http.ResponseWriter, r *http.Request) { jsonResponse(w, 200, a.history.List()) })
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.OnEvent != nil && strings.HasPrefix(r.URL.Path, "/v1/") {
			tracked := &statusWriter{ResponseWriter: w}
			w = tracked
			defer func() {
				status := tracked.status
				if status == 0 {
					status = 200
				}
				a.OnEvent(notifications.Event{Action: "request", Method: r.Method, Path: notificationPath(r.URL.Path), Status: status})
			}()
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		// Installation assets and the clipboard API require no authentication.
		if r.URL.Path == "/setup" || strings.HasPrefix(r.URL.Path, "/shortcuts/") {
			if !a.allow("downloads", 120) {
				apiError(w, 429, "rate_limited", "Try again later")
				return
			}
			if r.URL.Path == "/setup" {
				a.Shortcuts.Page(w, r)
			} else {
				a.Shortcuts.Download(w, r)
			}
			return
		}
		if r.Header.Get("Origin") != "" {
			apiError(w, 403, "browser_origin_rejected", "Use a native HTTP client")
			return
		}
		if r.Method == http.MethodOptions {
			apiError(w, 405, "method_not_allowed", "CORS is not enabled")
			return
		}
		if !a.allow("requests", a.cfg.RequestsPerMinute) {
			w.Header().Set("Retry-After", "60")
			apiError(w, 429, "rate_limited", "Try again later")
			return
		}
		// Bound concurrent payload processing.
		select {
		case a.slots <- struct{}{}:
			defer func() { <-a.slots }()
		default:
			apiError(w, 503, "busy", "Another transfer is in progress")
			return
		}
		device := "http"
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		r = r.WithContext(withDevice(ctx, device))
		defer func() {
			if recover() != nil {
				a.log.Error("request panic", "device", device)
				apiError(w, 500, "internal_error", "Unexpected server error")
			}
		}()
		mux.ServeHTTP(w, r)
	})
}

func (a *API) allow(key string, limit int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	b := a.buckets[key]
	if time.Since(b.start) >= time.Minute {
		b = bucket{start: time.Now()}
	}
	if b.count >= limit {
		return false
	}
	b.count++
	a.buckets[key] = b
	return true
}

func (a *API) readItem(w http.ResponseWriter, r *http.Request) (content.Item, error) {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil && r.Header.Get("Content-Type") != "" {
		return content.Item{}, errors.New("invalid Content-Type")
	}
	// Base64 JSON needs 4/3 of the decoded limit, plus a small envelope.
	wireLimit := a.cfg.MaxBytes
	if mt == "application/json" || mt == "application/base64" {
		wireLimit = (a.cfg.MaxBytes+2)/3*4 + 16384
	}
	r.Body = http.MaxBytesReader(w, r.Body, wireLimit)
	b, err := io.ReadAll(r.Body)
	if err != nil {
		return content.Item{}, err
	}
	wireBytes := len(b)
	wireMIME := r.Header.Get("Content-Type")
	if mt == "application/json" {
		var p payload
		dec := json.NewDecoder(strings.NewReader(string(b)))
		dec.DisallowUnknownFields()
		if err = dec.Decode(&p); err != nil {
			return content.Item{}, errors.New("invalid JSON payload")
		}
		if dec.Decode(&struct{}{}) != io.EOF {
			return content.Item{}, errors.New("only one JSON object is accepted")
		}
		switch p.Encoding {
		case "utf8":
			if p.MIME == "" {
				p.MIME = "text/plain"
			}
			b = []byte(p.Data)
		case "base64":
			b, err = base64.StdEncoding.DecodeString(p.Data)
			if err != nil {
				return content.Item{}, errors.New("invalid base64 payload")
			}
		default:
			return content.Item{}, errors.New("encoding must be utf8 or base64")
		}
		a.debugPayload(r, wireMIME, p.Encoding, p.MIME, wireBytes, b)
		return content.Parse(b, p.MIME, a.cfg.MaxBytes, a.cfg.MaxPixels)
	}
	encoding := "raw"
	if mt == "application/base64" {
		encoding = "base64"
		b, err = base64.StdEncoding.DecodeString(string(b))
		if err != nil {
			return content.Item{}, errors.New("invalid base64")
		}
		mt = ""
	}
	a.debugPayload(r, wireMIME, encoding, wireMIME, wireBytes, b)
	return content.Parse(b, mt, a.cfg.MaxBytes, a.cfg.MaxPixels)
}

func (a *API) debugPayload(r *http.Request, wireMIME, encoding, declaredMIME string, wireBytes int, data []byte) {
	if !a.log.Enabled(r.Context(), slog.LevelDebug) {
		return
	}
	detected, guess, prefix := content.Inspect(data)
	if utf8.Valid(data) {
		prefix = "omitted_text_payload"
	}
	a.log.Debug("incoming clipboard payload",
		"method", r.Method, "path", r.URL.Path,
		"wire_mime", wireMIME, "encoding", encoding,
		"declared_mime", declaredMIME, "wire_bytes", wireBytes,
		"decoded_bytes", len(data), "detected_mime", detected,
		"format_guess", guess, "first_bytes_hex", prefix)
}

func (a *API) putClipboard(w http.ResponseWriter, r *http.Request) {
	item, err := a.readItem(w, r)
	if err != nil {
		inputError(w, err)
		return
	}
	if err = a.clip.Write(r.Context(), item); err != nil {
		a.backendError(w, err)
		return
	}
	a.record(r, "clipboard.receive", item)
	jsonResponse(w, 200, map[string]any{"ok": true, "kind": item.Kind, "mime": item.MIME, "bytes": len(item.Data)})
}

func (a *API) saveFile(w http.ResponseWriter, r *http.Request) {
	item, err := a.readItem(w, r)
	if err != nil {
		inputError(w, err)
		return
	}
	name, err := storage.Save(a.cfg.DownloadDir, item)
	if err != nil {
		a.log.Error("file save failed")
		apiError(w, 500, "save_failed", "Cannot write the configured destination folder")
		return
	}
	if openErr := openfolder.Reveal(filepath.Join(a.cfg.DownloadDir, name)); openErr != nil {
		a.log.Warn("could not reveal received file location", "error", openErr)
	}
	a.history.Add(history.Entry{Device: deviceFrom(r.Context()), Action: "file.receive", Kind: item.Kind, Bytes: len(item.Data)}, item)
	if a.OnEvent != nil {
		a.OnEvent(notifications.Event{Action: "file.receive", Kind: item.Kind, FileName: name})
	}
	a.log.Info("transfer", "device", deviceFrom(r.Context()), "action", "file.receive", "kind", item.Kind, "bytes", len(item.Data), "filename", name)
	jsonResponse(w, 201, map[string]any{"ok": true, "filename": name, "kind": item.Kind, "bytes": len(item.Data)})
}

func (a *API) getClipboard(w http.ResponseWriter, r *http.Request) {
	item, err := a.clip.Read(r.Context())
	if err != nil {
		a.backendError(w, err)
		return
	}
	item, err = content.Parse(item.Data, item.MIME, a.cfg.MaxBytes, a.cfg.MaxPixels)
	if err != nil {
		inputError(w, err)
		return
	}
	a.record(r, "clipboard.send", item)
	if r.URL.Path != "/v1/clipboard/file" && (r.URL.Query().Get("format") == "json" || strings.Contains(r.Header.Get("Accept"), "application/json")) {
		encoding, data := "utf8", string(item.Data)
		if item.Kind == "image" {
			encoding = "base64"
			data = base64.StdEncoding.EncodeToString(item.Data)
		}
		jsonResponse(w, 200, map[string]any{"kind": item.Kind, "mime": item.MIME, "encoding": encoding, "data": data})
		return
	}
	w.Header().Set("Content-Type", item.MIME)
	w.Header().Set("Content-Length", fmt.Sprint(len(item.Data)))
	if r.URL.Path == "/v1/clipboard/file" {
		w.Header().Set("Content-Disposition", `attachment; filename="clipboard`+item.Extension()+`"`)
	}
	w.WriteHeader(200)
	_, _ = w.Write(item.Data)
}

func (a *API) backendError(w http.ResponseWriter, err error) {
	if errors.Is(err, clipboard.ErrEmpty) {
		apiError(w, 404, "clipboard_empty", "Clipboard has no supported content")
		return
	}
	if errors.Is(err, clipboard.ErrSensitive) {
		apiError(w, 403, "sensitive_content", "Clipboard is marked sensitive")
		return
	}
	a.log.Warn("clipboard operation failed")
	apiError(w, 503, "clipboard_unavailable", "Cannot access the clipboard in this desktop session")
}

func (a *API) record(r *http.Request, action string, item content.Item) {
	device := deviceFrom(r.Context())
	a.history.Add(history.Entry{Device: device, Action: action, Kind: item.Kind, Bytes: len(item.Data)}, item)
	if a.OnEvent != nil {
		a.OnEvent(notifications.Event{Action: action, Kind: item.Kind})
	}
	a.log.Info("transfer", "device", device, "action", action, "kind", item.Kind, "bytes", len(item.Data))
}
func inputError(w http.ResponseWriter, err error) {
	var large *http.MaxBytesError
	if errors.As(err, &large) || errors.Is(err, content.ErrTooLarge) {
		apiError(w, 413, "too_large", "Content exceeds the size or resolution limit")
		return
	}
	if errors.Is(err, content.ErrUnsupported) {
		apiError(w, 415, "unsupported_content", err.Error())
		return
	}
	apiError(w, 400, "invalid_content", err.Error())
}
func apiError(w http.ResponseWriter, status int, code, message string) {
	jsonResponse(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}
func jsonResponse(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
