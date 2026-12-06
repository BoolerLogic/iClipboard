package instance

import (
	"errors"
	"os"
	"path/filepath"
)

var ErrRunning = errors.New("iClipboard ya está abierto; utiliza su icono de bandeja")

type Lock struct{ file *os.File }

func Acquire(configPath string) (*Lock, error) {
	if err := os.MkdirAll(filepath.Dir(configPath), 0700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(configPath+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = lock(f); err != nil {
		_ = f.Close()
		return nil, err
	}
	return &Lock{file: f}, nil
}
func (l *Lock) Close() error { return l.file.Close() }
