// Package shortcuts serves localized, Apple-signed downloads from the release bundle.
package shortcuts

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

//go:embed assets
var bundled embed.FS

type Definition struct{ ID, Name, Description string }

var Catalog = []Definition{
	{"send", "Enviar al PC", "Envía texto o una imagen desde tu iPhone."},
	{"receive", "Obtener del PC", "Recibe el portapapeles de tu ordenador."},
	{"save_pc", "Guardar en el PC", "Guarda lo que has copiado como archivo."},
	{"save_iphone", "Guardar en el iPhone", "Guarda una imagen en Fotos o un texto en Archivos."},
}

const MaxFileBytes = 10 << 20

type Store struct{ Dir string }

func New(dir string) *Store { return &Store{Dir: dir} }

// IsSigned checks the Apple shortcut container header. Apple verifies its signature on import.
func IsSigned(b []byte) bool {
	return len(b) > 4 && len(b) <= MaxFileBytes && bytes.Equal(b[:4], []byte("AEA1"))
}

func known(id string) bool {
	for _, definition := range Catalog {
		if definition.ID == id {
			return true
		}
	}
	return false
}

func normalizeLanguage(language string) string {
	if strings.EqualFold(strings.TrimSpace(language), "en") {
		return "en"
	}
	return "es"
}

func requestLanguage(r *http.Request) string {
	if value := strings.TrimSpace(r.URL.Query().Get("lang")); value != "" {
		return normalizeLanguage(value)
	}
	first := strings.TrimSpace(strings.Split(r.Header.Get("Accept-Language"), ",")[0])
	if strings.HasPrefix(strings.ToLower(first), "en") {
		return "en"
	}
	return "es"
}

func (s *Store) Read(id, language string) ([]byte, error) {
	if !known(id) {
		return nil, os.ErrNotExist
	}
	language = normalizeLanguage(language)
	name := filepath.ToSlash(filepath.Join("assets", language, id+".shortcut"))
	var data []byte
	if s.Dir == "" {
		value, err := bundled.ReadFile(name)
		if err != nil {
			return nil, err
		}
		data = value
	} else {
		file, err := os.Open(filepath.Join(s.Dir, language, id+".shortcut"))
		if err != nil {
			return nil, err
		}
		data, err = io.ReadAll(io.LimitReader(file, MaxFileBytes+1))
		closeErr := file.Close()
		if err == nil {
			err = closeErr
		}
		if err != nil {
			return nil, err
		}
	}
	if !IsSigned(data) {
		return nil, errors.New("shortcut is not a valid signed Apple container")
	}
	return data, nil
}

func (s *Store) Count(language string) int {
	count := 0
	for _, definition := range Catalog {
		if _, err := s.Read(definition.ID, language); err == nil {
			count++
		}
	}
	return count
}

func (s *Store) Download(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/shortcuts/"), ".shortcut")
	language := requestLanguage(r)
	data, err := s.Read(id, language)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment; filename="+strconv.Quote(downloadFilename(id, language)))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", fmt.Sprint(len(data)))
	if r.Method == http.MethodGet {
		_, _ = w.Write(data)
	}
}

func downloadFilename(id, language string) string {
	names := map[string]map[string]string{
		"send":        {"es": "Enviar-al-PC-iClipboard.shortcut", "en": "Send-to-PC-iClipboard.shortcut"},
		"receive":     {"es": "Obtener-del-PC-iClipboard.shortcut", "en": "Get-from-PC-iClipboard.shortcut"},
		"save_pc":     {"es": "Guardar-en-el-PC-iClipboard.shortcut", "en": "Save-on-PC-iClipboard.shortcut"},
		"save_iphone": {"es": "Guardar-en-el-iPhone-iClipboard.shortcut", "en": "Save-on-iPhone-iClipboard.shortcut"},
	}
	return names[id][normalizeLanguage(language)]
}
