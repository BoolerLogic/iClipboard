package instance

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestSingleInstance(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	a, err := Acquire(p)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := Acquire(p); !errors.Is(err, ErrRunning) {
		if b != nil {
			_ = b.Close()
		}
		t.Fatalf("second lock: %v", err)
	}
	_ = a.Close()
	b, err := Acquire(p)
	if err != nil {
		t.Fatal("lock was not released", err)
	}
	_ = b.Close()
}
