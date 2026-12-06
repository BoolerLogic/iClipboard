package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"testing"
)

func TestCustomIPRequiresValidAddressAndPresetIgnoresCustomInput(t *testing.T) {
	SetLanguage("es")
	defer SetLanguage("es")
	values := map[string]string{"Ethernet · 192.168.1.20": "192.168.1.20"}
	for _, tc := range []struct {
		selected, custom, want string
		valid                  bool
	}{
		{"IP personalizada", "192.168.1.25", "192.168.1.25", true},
		{"IP personalizada", "::1", "::1", true},
		{"IP personalizada", "999.1.1.1", "", false},
		{"IP personalizada", "oficina.local", "", false},
		{"IP personalizada", "", "", false},
		{"Ethernet · 192.168.1.20", "invalid", "192.168.1.20", true},
	} {
		got, err := resolveListenHost(tc.selected, tc.custom, values)
		if (err == nil) != tc.valid || got != tc.want {
			t.Fatal(tc.selected, tc.custom, got, err)
		}
	}
}

func TestMDNSFieldGrowsWithTextIncludingValidationSpace(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(premiumTheme{})
	field := widget.NewEntry()
	field.Validator = func(string) error { return nil }
	suffix := widget.NewLabel(".local")
	name := container.New(&connectionNameLayout{entry: field, suffix: suffix}, field, suffix)
	name.Resize(fyne.NewSize(800, 50))
	field.OnChanged = func(string) { name.Refresh() }
	previous := float32(0)
	for _, value := range []string{"iclipboard", "iclipboard-mi-ordenador", "iclipboard-mi-ordenador-con-un-nombre-muy-largo"} {
		field.SetText(value)
		if field.Size().Width <= previous {
			t.Fatalf("field did not grow for %q: %v", value, field.Size())
		}
		natural := widget.NewEntry()
		natural.Wrapping = fyne.TextWrapOff
		natural.Scroll = fyne.ScrollNone
		natural.Validator = field.Validator
		natural.SetText(value)
		required := natural.MinSize().Width
		if field.Size().Width < required {
			t.Fatalf("field omits text or validation padding: %v < %v", field.Size().Width, required)
		}
		if suffix.Position().X != field.Size().Width+theme.InnerPadding() {
			t.Fatal("suffix is not next to the field")
		}
		previous = field.Size().Width
	}
}
