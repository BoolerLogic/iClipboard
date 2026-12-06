package ui

import (
	"fyne.io/fyne/v2/lang"
	"testing"
)

func TestLanguageSwitchAlsoUpdatesFrameworkMenus(t *testing.T) {
	defer SetLanguage("es")
	for _, tc := range []struct{ language, title, copy, name string }{
		{"en", "Your latest transfers.", "Copy", "Name"},
		{"es", "Lo último que has compartido.", "Copiar", "Nombre"},
		{"en", "Your latest transfers.", "Copy", "Name"},
	} {
		SetLanguage(tc.language)
		if T("Lo último que has compartido.") != tc.title || lang.L("Copy") != tc.copy || lang.X("file.name", "Name") != tc.name {
			t.Fatal("language did not reach all interface layers", tc.language)
		}
	}
}
