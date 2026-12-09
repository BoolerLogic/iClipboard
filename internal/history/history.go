package history

import (
	"bytes"
	"errors"
	"golang.org/x/image/draw"
	"iclipboard/internal/config"
	"iclipboard/internal/content"
	"image"
	"image/png"
	"strings"
	"sync"
	"time"
)

type Entry struct {
	ID        uint64    `json:"id"`
	Time      time.Time `json:"time"`
	Device    string    `json:"device"`
	Action    string    `json:"action"`
	Kind      string    `json:"kind"`
	Bytes     int       `json:"bytes"`
	Preview   string    `json:"-"`
	Thumbnail []byte    `json:"-"`
	Available bool      `json:"available"`
	item      content.Item
}

type History struct {
	mu          sync.RWMutex
	entries     []Entry
	nextID      uint64
	storedBytes int
}

const MaxStoredBytes = 64 << 20

var ErrUnavailable = errors.New("el contenido ya no está disponible en el historial")

func (h *History) Add(e Entry, items ...content.Item) {
	if len(items) > 0 {
		e.item = items[0]
		e.item.Data = bytes.Clone(items[0].Data)
		e.Available = true
		if e.Kind == "text" {
			e.Preview = strings.ReplaceAll(Prefix(string(e.item.Data), 180), "\n", " ")
		} else {
			e.Thumbnail = thumbnail(e.item.Data)
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	e.Time = time.Now().UTC()
	h.nextID++
	e.ID = h.nextID
	h.storedBytes += len(e.item.Data)
	h.entries = append([]Entry{e}, h.entries...)
	if len(h.entries) > 10 {
		h.storedBytes -= len(h.entries[10].item.Data)
		clear(h.entries[10:])
		h.entries = h.entries[:10]
	}
	for i := len(h.entries) - 1; i >= 0 && h.storedBytes > MaxStoredBytes; i-- {
		h.storedBytes -= len(h.entries[i].item.Data)
		h.entries[i].item.Data = nil
		h.entries[i].Thumbnail = nil
		h.entries[i].Preview = ""
		h.entries[i].Available = false
	}
}
func (h *History) List() []Entry {
	h.mu.RLock()
	defer h.mu.RUnlock()
	entries := append([]Entry{}, h.entries...)
	for i := range entries {
		entries[i].item = content.Item{}
		entries[i].Thumbnail = bytes.Clone(entries[i].Thumbnail)
	}
	return entries
}
func (h *History) Clear() { h.mu.Lock(); defer h.mu.Unlock(); h.entries = nil; h.storedBytes = 0 }
func (h *History) Get(id uint64) (content.Item, error) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, e := range h.entries {
		if e.ID == id && e.Available {
			i := e.item
			i.Data = bytes.Clone(i.Data)
			return i, nil
		}
	}
	return content.Item{}, ErrUnavailable
}

func Prefix(s string, limit int) string {
	n := 0
	for i := range s {
		if n == limit {
			return s[:i] + "…"
		}
		n++
	}
	return s
}
func thumbnail(data []byte) []byte {
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width) > config.DefaultMaxPixels/int64(cfg.Height) {
		return nil
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	w, h := 160, 120
	if cfg.Width*120 > cfg.Height*160 {
		h = cfg.Height * 160 / cfg.Width
	} else {
		w = cfg.Width * 120 / cfg.Height
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.ApproxBiLinear.Scale(out, out.Bounds(), img, img.Bounds(), draw.Src, nil)
	var b bytes.Buffer
	if png.Encode(&b, out) != nil {
		return nil
	}
	return b.Bytes()
}
