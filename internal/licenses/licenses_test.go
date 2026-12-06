package licenses

import (
	"strings"
	"testing"
)

func TestEmbeddedLicensesCoverSupportedPlatforms(t *testing.T) {
	notices := All()
	if len(notices) == 0 {
		t.Fatal("no embedded license notices")
	}
	for _, notice := range notices {
		if strings.TrimSpace(notice.Name) == "" || strings.TrimSpace(notice.Text) == "" {
			t.Fatal("empty license notice")
		}
	}
	for _, required := range []string{"iClipboard / LICENSE", "Go standard library / LICENSE", "fyne.io/fyne/v2@", "github.com/go-gl/glfw/", "github.com/gen2brain/h265@", "github.com/grandcat/zeroconf@", "golang.design/x/clipboard@"} {
		found := false
		for _, notice := range notices {
			if strings.HasPrefix(notice.Name, required) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("missing license for %s", required)
		}
	}
}
