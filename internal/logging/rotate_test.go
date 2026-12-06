package logging

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRotationDuringSession(t *testing.T) {
	p := filepath.Join(t.TempDir(), "app.log")
	w, err := Open(p, 8)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	for _, s := range []string{"first\n", "second\n", "third\n"} {
		if _, err = w.Write([]byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := os.ReadFile(p)
	old, _ := os.ReadFile(p + ".1")
	if string(b) != "third\n" || string(old) != "second\n" {
		t.Fatal(string(b), string(old))
	}
}
