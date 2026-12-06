package logging

import (
	"os"
	"sync"
)

// Writer keeps at most one current log and one backup, including during long sessions.
type Writer struct {
	mu   sync.Mutex
	path string
	max  int64
	file *os.File
	size int64
}

func Open(path string, max int64) (*Writer, error) {
	w := &Writer{path: path, max: max}
	if err := w.open(); err != nil {
		return nil, err
	}
	return w, nil
}
func (w *Writer) open() error {
	f, err := os.OpenFile(w.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return err
	}
	w.file = f
	w.size = info.Size()
	return nil
}
func (w *Writer) Write(b []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.size > 0 && w.size+int64(len(b)) > w.max {
		if err := w.file.Close(); err != nil {
			return 0, err
		}
		_ = os.Remove(w.path + ".1")
		if err := os.Rename(w.path, w.path+".1"); err != nil {
			_ = w.open()
			return 0, err
		}
		if err := w.open(); err != nil {
			return 0, err
		}
	}
	n, err := w.file.Write(b)
	w.size += int64(n)
	return n, err
}
func (w *Writer) Close() error { w.mu.Lock(); defer w.mu.Unlock(); return w.file.Close() }
