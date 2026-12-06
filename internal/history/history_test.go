package history

import (
	"bytes"
	"encoding/json"
	"errors"
	"iclipboard/internal/content"
	"image"
	"image/color"
	"image/png"
	"sync"
	"testing"
)

func TestBoundedHistoryIsNewestFirstAndIndependent(t *testing.T) {
	h := &History{}
	for i := 0; i < 15; i++ {
		h.Add(Entry{Bytes: i})
	}
	entries := h.List()
	if len(entries) != 10 || entries[0].Bytes != 14 || entries[9].Bytes != 5 {
		t.Fatal(entries)
	}
	entries[0].Bytes = 0
	if h.List()[0].Bytes != 14 {
		t.Fatal("snapshot mutates stored history")
	}
	h.Clear()
	if len(h.List()) != 0 {
		t.Fatal("history not cleared")
	}
}

func TestRetainedTextIsIndependentAndNeverSerialized(t *testing.T) {
	h := &History{}
	item := content.Item{Kind: "text", MIME: "text/plain", Data: []byte("Texto privado\ncon emoji 🍎")}
	expected := bytes.Clone(item.Data)
	h.Add(Entry{Kind: item.Kind, Bytes: len(item.Data)}, item)
	id := h.List()[0].ID
	item.Data[0] = 'X'
	got, err := h.Get(id)
	if err != nil || !bytes.Equal(got.Data, expected) {
		t.Fatalf("history changed: %q, %v", got.Data, err)
	}
	got.Data[0] = 'Y'
	again, _ := h.Get(id)
	if !bytes.Equal(again.Data, expected) {
		t.Fatal("retrieved content aliases stored data")
	}
	metadata, err := json.Marshal(h.List())
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range [][]byte{expected, []byte("Texto privado"), []byte("Preview"), []byte("Data")} {
		if bytes.Contains(metadata, secret) {
			t.Fatalf("content leaked into metadata: %s", metadata)
		}
	}
	h.Clear()
	if _, err = h.Get(id); !errors.Is(err, ErrUnavailable) {
		t.Fatal("cleared content remains accessible")
	}
	h.Add(Entry{Kind: "text"}, content.Item{Kind: "text", Data: []byte("new")})
	if h.List()[0].ID == id {
		t.Fatal("cleared IDs were reused")
	}
}

func TestImageThumbnailAndFullRecovery(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 320, 200))
	img.Set(160, 100, color.RGBA{R: 255, A: 255})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	h := &History{}
	h.Add(Entry{Kind: "image"}, content.Item{Kind: "image", MIME: "image/png", Data: b.Bytes()})
	rows := h.List()
	thumb, err := png.DecodeConfig(bytes.NewReader(rows[0].Thumbnail))
	if err != nil || thumb.Width > 160 || thumb.Height > 120 {
		t.Fatalf("bad thumbnail: %+v %v", thumb, err)
	}
	rows[0].Thumbnail[0] = 0
	if h.List()[0].Thumbnail[0] != 137 {
		t.Fatal("thumbnail snapshot aliases stored image")
	}
	item, err := h.Get(rows[0].ID)
	if err != nil || !bytes.Equal(item.Data, b.Bytes()) {
		t.Fatal("image recovery lost original content")
	}
}

func TestContentBudgetEvictsOldDataButKeepsMetadata(t *testing.T) {
	h := &History{}
	h.Add(Entry{Kind: "text"}, content.Item{Kind: "text", Data: []byte("old")})
	old := h.List()[0].ID
	large := make([]byte, MaxStoredBytes)
	h.Add(Entry{Kind: "text"}, content.Item{Kind: "text", Data: large})
	rows := h.List()
	if len(rows) != 2 || !rows[0].Available || rows[1].Available {
		t.Fatal("content budget not enforced")
	}
	if _, err := h.Get(old); !errors.Is(err, ErrUnavailable) {
		t.Fatal("evicted content remains accessible")
	}
}

func TestConcurrentTransfersKeepTenRecoverableItems(t *testing.T) {
	h := &History{}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 20 {
				h.Add(Entry{Kind: "text"}, content.Item{Kind: "text", Data: []byte("hello")})
				_ = h.List()
			}
		})
	}
	wg.Wait()
	rows := h.List()
	if len(rows) != 10 {
		t.Fatal(len(rows))
	}
	for _, row := range rows {
		if _, err := h.Get(row.ID); err != nil {
			t.Fatal(err)
		}
	}
}
