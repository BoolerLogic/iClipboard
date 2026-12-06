package shortcuts

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSignedSet(t *testing.T, root, language string) {
	t.Helper()
	directory := filepath.Join(root, language)
	if err := os.MkdirAll(directory, 0700); err != nil {
		t.Fatal(err)
	}
	for _, definition := range Catalog {
		data := []byte("AEA1" + language + "-" + definition.ID)
		if err := os.WriteFile(filepath.Join(directory, definition.ID+".shortcut"), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDownloadsUseTheRequestedLanguage(t *testing.T) {
	root := t.TempDir()
	writeSignedSet(t, root, "en")
	writeSignedSet(t, root, "es")
	store := New(root)
	if store.Count("en") != 4 || store.Count("es") != 4 {
		t.Fatal("expected four signed shortcuts in each language")
	}
	for _, test := range []struct {
		language, want, filename string
	}{
		{"en", "AEA1en-send", "Send-to-PC-iClipboard.shortcut"},
		{"es", "AEA1es-send", "Enviar-al-PC-iClipboard.shortcut"},
	} {
		request := httptest.NewRequest("GET", "/shortcuts/send.shortcut?lang="+test.language, nil)
		response := httptest.NewRecorder()
		store.Download(response, request)
		if response.Code != 200 || response.Body.String() != test.want ||
			!strings.Contains(response.Header().Get("Content-Disposition"), test.filename) {
			t.Fatalf("wrong %s download: status=%d headers=%v body=%q",
				test.language, response.Code, response.Header(), response.Body.String())
		}
	}
	for _, path := range []string{"/shortcuts/../config.json", "/shortcuts/unknown.shortcut", "/shortcuts/send.shortcut/extra"} {
		response := httptest.NewRecorder()
		store.Download(response, httptest.NewRequest("GET", path, nil))
		if response.Code != 404 {
			t.Fatal(path, response.Code)
		}
	}
}

func TestSetupPageShowsLocaleAndWiFiRequirement(t *testing.T) {
	store := New(t.TempDir())
	for _, test := range []struct {
		path, header, language, want string
	}{
		{"/setup?lang=en", "es-ES", "en", "Send to PC"},
		{"/setup", "en-US,en;q=0.9", "en", "Send to PC"},
		{"/setup?lang=es", "en-US", "es", "Enviar al PC"},
	} {
		request := httptest.NewRequest("GET", test.path, nil)
		request.Header.Set("Accept-Language", test.header)
		response := httptest.NewRecorder()
		store.Page(response, request)
		if response.Code != 200 || response.Header().Get("Content-Language") != test.language {
			t.Fatalf("wrong locale for %s", test.path)
		}
		if !strings.Contains(response.Body.String(), "same local network") &&
			!strings.Contains(response.Body.String(), "misma red local") {
			t.Fatal("Wi-Fi/network requirement missing")
		}
		if !strings.Contains(response.Body.String(), test.want) ||
			strings.Contains(response.Body.String(), "/shortcuts/") {
			t.Fatalf("pending shortcut page was unexpected: %s", response.Body.String())
		}
	}
}
