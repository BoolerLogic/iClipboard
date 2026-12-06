package instance

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestControlShowsSameExecutableAndGracefullyHandsOver(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	lock, err := Acquire(path)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	shown := make(chan struct{}, 1)
	control, err := ServeControl(path, func() error { shown <- struct{}{}; return nil }, func() { _ = lock.Close() })
	if err != nil {
		t.Fatal(err)
	}
	defer control.Close()
	activated, err := ActivateExisting(path)
	if err != nil || !activated {
		t.Fatal(activated, err)
	}
	select {
	case <-shown:
	case <-time.After(time.Second):
		t.Fatal("existing window not activated")
	}
	activated, err = activate(path, filepath.Join(t.TempDir(), "new-version.exe"))
	if err != nil || activated {
		t.Fatal(activated, err)
	}
	next, err := Acquire(path)
	if err != nil {
		t.Fatal("old lock not released", err)
	}
	_ = next.Close()
}
func TestControlRejectsUnauthenticatedAndBrowserRequests(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	quits := make(chan struct{}, 1)
	control, err := ServeControl(path, nil, func() { quits <- struct{}{} })
	if err != nil {
		t.Fatal(err)
	}
	defer control.Close()
	data, _ := os.ReadFile(path + ".control.json")
	var rec record
	_ = json.Unmarshal(data, &rec)
	for _, browser := range []bool{false, true} {
		req, _ := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d/quit", rec.Port), nil)
		if browser {
			req.Header.Set("Origin", "https://example.com")
			req.Header.Set("Authorization", "Bearer "+rec.Secret)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != 403 {
			t.Fatal(resp.StatusCode)
		}
	}
	select {
	case <-quits:
		t.Fatal("unauthorized shutdown")
	default:
	}
}
func TestLegacyVersionHasActionableFallback(t *testing.T) {
	_, err := ActivateExisting(filepath.Join(t.TempDir(), "config.json"))
	if !errors.Is(err, ErrLegacy) {
		t.Fatal(err)
	}
}

func TestUnresponsiveWindowIsNotReportedAsActivated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	control, err := ServeControl(path, func() error { return errors.New("window closed") }, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer control.Close()
	activated, err := ActivateExisting(path)
	if activated || err == nil {
		t.Fatal("closed window was incorrectly acknowledged")
	}
}
