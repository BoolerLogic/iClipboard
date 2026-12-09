package server

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestRTFDTransfersBecomePlainText(t *testing.T) {
	data, err := os.ReadFile("../content/testdata/live-text.rtfd")
	if err != nil {
		t.Fatal(err)
	}
	jsonBody, err := json.Marshal(payload{Encoding: "base64", MIME: "application/rtfd", Data: base64.StdEncoding.EncodeToString(data)})
	if err != nil {
		t.Fatal(err)
	}
	want := "Producto\tCantidad\nCaf\u00e9\t2\n"
	for _, tc := range []struct {
		name, mime string
		body       []byte
	}{
		{"raw", "application/rtfd", data},
		{"shortcut", "application/base64", []byte(base64.StdEncoding.EncodeToString(data))},
		{"json", "application/json", jsonBody},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := setup(t)
			result := f.request("POST", "/v1/clipboard", tc.mime, tc.body)
			if result.Code != 200 {
				t.Fatal(result.Code, result.Body.String())
			}
			result = f.request("GET", "/v1/clipboard", "", nil)
			if result.Code != 200 || result.Body.String() != want || result.Header().Get("Content-Type") != "text/plain; charset=utf-8" {
				t.Fatal("clipboard is not clean text", result.Code)
			}
			result = f.request("POST", "/v1/files", tc.mime, tc.body)
			if result.Code != 201 {
				t.Fatal(result.Code, result.Body.String())
			}
			entries, err := os.ReadDir(f.cfg.DownloadDir)
			if err != nil || len(entries) != 1 {
				t.Fatal("unexpected file count", err)
			}
			file := entries[0].Name()
			saved, err := os.ReadFile(filepath.Join(f.cfg.DownloadDir, file))
			if err != nil || filepath.Ext(file) != ".txt" || string(saved) != want {
				t.Fatal("saved file is not clean text", err)
			}
			for _, row := range f.api.history.List() {
				item, err := f.api.history.Get(row.ID)
				if err != nil || item.Kind != "text" || string(item.Data) != want {
					t.Fatal("history is not clean text", err)
				}
			}
		})
	}
}

func TestInvalidRTFDDoesNotChangeClipboardOrCreateFiles(t *testing.T) {
	for _, path := range []string{"/v1/clipboard", "/v1/files"} {
		f := setup(t)
		original := string(f.clip.item.Data)
		result := f.request("POST", path, "application/base64", []byte(base64.StdEncoding.EncodeToString([]byte("rtfd\x00\x00\x00\x00\x03\x00\x00\x00"))))
		if result.Code != 400 {
			t.Fatal(result.Code, result.Body.String())
		}
		if string(f.clip.item.Data) != original || len(f.api.history.List()) != 0 {
			t.Fatal("malformed input changed application state")
		}
		entries, err := os.ReadDir(f.cfg.DownloadDir)
		if err != nil || len(entries) != 0 {
			t.Fatal("malformed input created a file", err)
		}
	}
}
