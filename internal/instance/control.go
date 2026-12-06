package instance

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var ErrLegacy = errors.New("La versión anterior sigue abierta. Sal de ella desde su bandeja y vuelve a abrir esta versión. Los próximos cambios de versión permitirán el relevo automático.")

type record struct {
	Port       int    `json:"port"`
	Secret     string `json:"secret"`
	Executable string `json:"executable"`
	Digest     string `json:"digest"`
}
type Control struct {
	server *http.Server
	path   string
	once   sync.Once
}

// ServeControl is local-only, authenticated with an independent random secret in
// a private file. This control channel is independent from the clipboard HTTP API.
func ServeControl(configPath string, onShow func() error, onQuit func()) (*Control, error) {
	configPath, err := filepath.Abs(configPath)
	if err != nil {
		return nil, err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	secret := make([]byte, 32)
	if _, err = rand.Read(secret); err != nil {
		_ = listener.Close()
		return nil, err
	}
	exe, err := os.Executable()
	if err != nil {
		_ = listener.Close()
		return nil, err
	}
	digest, err := executableDigest(exe)
	if err != nil {
		_ = listener.Close()
		return nil, err
	}
	rec := record{listener.Addr().(*net.TCPAddr).Port, hex.EncodeToString(secret), exe, digest}
	path := configPath + ".control.json"
	b, _ := json.Marshal(rec)
	f, err := os.CreateTemp(filepath.Dir(path), ".control-*")
	if err != nil {
		_ = listener.Close()
		return nil, err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	_ = os.Remove(f.Name())
	if err != nil {
		_ = listener.Close()
		return nil, err
	}
	var quitOnce sync.Once
	server := &http.Server{ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 2 * time.Second, WriteTimeout: 2 * time.Second, IdleTimeout: 2 * time.Second, MaxHeaderBytes: 4096}
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != "" || r.Method != "POST" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+rec.Secret)) != 1 {
			http.Error(w, "Forbidden", 403)
			return
		}
		switch r.URL.Path {
		case "/show":
			if onShow != nil {
				if err := onShow(); err != nil {
					http.Error(w, "La ventana no responde. Cierra la instancia bloqueada y vuelve a abrir iClipboard.", 503)
					return
				}
			}
			w.WriteHeader(204)
		case "/quit":
			w.WriteHeader(204)
			if flush, ok := w.(http.Flusher); ok {
				flush.Flush()
			}
			quitOnce.Do(func() {
				if onQuit != nil {
					go onQuit()
				}
			})
		default:
			http.NotFound(w, r)
		}
	})
	go func() { _ = server.Serve(listener) }()
	return &Control{server: server, path: path}, nil
}
func (c *Control) Close() { c.once.Do(func() { _ = c.server.Close(); _ = os.Remove(c.path) }) }

// ActivateExisting shows the same executable, or gracefully asks a previous
// executable to exit. It never searches for or terminates arbitrary processes.
// A false result means the caller should retry acquiring the instance lock.
func ActivateExisting(configPath string) (bool, error) {
	return activate(configPath, "")
}
func activate(configPath, forceExecutable string) (bool, error) {
	path, err := filepath.Abs(configPath)
	if err != nil {
		return false, err
	}
	b, err := os.ReadFile(path + ".control.json")
	if err != nil {
		return false, ErrLegacy
	}
	var rec record
	if err = json.Unmarshal(b, &rec); err != nil || rec.Port < 1 || rec.Port > 65535 || len(rec.Secret) != 64 {
		return false, ErrLegacy
	}
	exe, err := os.Executable()
	if err != nil {
		return false, err
	}
	if forceExecutable != "" {
		exe = forceExecutable
	}
	same := filepath.Clean(exe) == filepath.Clean(rec.Executable)
	if strings.EqualFold(filepath.VolumeName(exe), filepath.VolumeName(rec.Executable)) && filepath.VolumeName(exe) != "" {
		same = strings.EqualFold(filepath.Clean(exe), filepath.Clean(rec.Executable))
	}
	if same {
		digest, e := executableDigest(exe)
		if e != nil {
			return false, e
		}
		same = digest == rec.Digest
	}
	action := "quit"
	if same {
		action = "show"
	}
	req, _ := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d/%s", rec.Port, action), nil)
	req.Header.Set("Authorization", "Bearer "+rec.Secret)
	// Never use HTTP_PROXY for the local control channel.
	transport := &http.Transport{Proxy: nil}
	defer transport.CloseIdleConnections()
	client := &http.Client{Timeout: 3 * time.Second, Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return false, fmt.Errorf("no se pudo avisar a la versión abierta: %w", err)
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1024))
	_ = resp.Body.Close()
	if resp.StatusCode != 204 {
		if same && resp.StatusCode == 503 {
			return false, errors.New("La ventana de iClipboard no responde. Cierra la instancia bloqueada y vuelve a abrirla.")
		}
		return false, errors.New("la versión abierta rechazó el relevo")
	}
	if same {
		return true, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		lock, err := Acquire(path)
		if err == nil {
			_ = lock.Close()
			return false, nil
		}
		if !errors.Is(err, ErrRunning) {
			return false, err
		}
		select {
		case <-ctx.Done():
			return false, errors.New("la versión anterior todavía se está cerrando; vuelve a abrir esta versión en unos segundos")
		case <-ticker.C:
		}
	}
}
func executableDigest(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
