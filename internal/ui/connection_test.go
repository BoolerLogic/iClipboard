package ui

import "testing"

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
