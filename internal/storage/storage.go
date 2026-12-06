package storage

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"time"

	"iclipboard/internal/content"
)

// Save never accepts a remote path or filename. O_EXCL prevents overwriting existing files.
func Save(dir string, item content.Item) (string, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	suffix := make([]byte, 8)
	if _, err := rand.Read(suffix); err != nil {
		return "", err
	}
	name := "iclipboard-" + time.Now().UTC().Format("20060102-150405") + "-" + hex.EncodeToString(suffix) + item.Extension()
	path := filepath.Join(dir, name)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	_, err = f.Write(item.Data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		_ = os.Remove(path)
		if err != nil {
			return "", err
		}
		return "", closeErr
	}
	return name, nil
}
