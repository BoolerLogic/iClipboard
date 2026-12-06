package storage

import (
	"os"
	"path/filepath"
	"testing"

	"iclipboard/internal/content"
)

func TestSavedFilesNeverOverwrite(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "incoming")
	i := content.Item{Kind: "text", Data: []byte("hello")}
	a, err := Save(dir, i)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Save(dir, i)
	if err != nil || a == b {
		t.Fatal(a, b, err)
	}
	for _, name := range []string{a, b} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(data) != "hello" {
			t.Fatal(name, err)
		}
	}
}
