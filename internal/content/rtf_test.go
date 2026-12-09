package content

import (
	"errors"
	"strings"
	"testing"
)

func TestRTFPlainText(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{`{\rtf1\ansi\ansicpg1252{\fonttbl\f0 Helvetica;}\f0 Pepe es un maquina}`, "Pepe es un maquina"},
		{`{\rtf1 Espa\'f1ol: caf\'e9}`, "Espa\u00f1ol: caf\u00e9"},
		{`{\rtf1\uc1 \u20320?\u22909? \u-10179?\u-8704?}`, "\u4f60\u597d \U0001f600"},
		{`{\rtf1 One\par Two\tab Three}`, "One\nTwo\tThree"},
		{`{\rtf1 \{literal\} \\ slash}`, "{literal} \\ slash"},
		{"{\\rtf1 One\\\nTwo}", "One\nTwo"},
		{`{\rtf1{\*\private hidden}{\field{\*\fldinst HYPERLINK "secret"}{\fldrslt visible}}}`, "visible"},
		{`{\rtf1 Before{\pict\bin3 }{}}after}`, "Beforeafter"},
		{`{\rtf1}`, ""},
		{`{\rtf1 \u-10179?x}`, "\uFFFDx"},
	} {
		text, ok, err := plainRTF([]byte(tc.input), 1<<20)
		if err != nil || !ok || string(text) != tc.want {
			t.Fatalf("input %q: got %q, want %q (%v)", tc.input, text, tc.want, err)
		}
	}
}

func TestRTFRejectsMalformedInput(t *testing.T) {
	for _, input := range []string{
		`{\rtf`, `{\rtf10 bad}`, `{\rtf1`, `{\rtf1 }}`, `{\rtf1 OK}trailing`,
		`{\rtf1\bin-1 bad}`, `{\rtf1\bin999 short}`, `{\rtf1\bin missing}`,
		`{\rtf1\bin9999999999999999999999999999999999999999 bad}`,
		`{\rtf1\u missing}`, `{\rtf1\u999999?}`, `{\rtf1\uc-1 bad}`, `{\rtf1\uc17 bad}`,
		`{\rtf1\'zz}`, `{\rtf1\'a}`, "{\\rtf1\\",
	} {
		_, recognized, err := plainRTF([]byte(input), 1<<20)
		if !recognized || err == nil {
			t.Fatalf("accepted invalid RTF %q", input)
		}
	}
}

func TestRTFLimits(t *testing.T) {
	deep := `{\rtf1 ` + strings.Repeat("{", 256) + "x" + strings.Repeat("}", 257)
	if _, _, err := plainRTF([]byte(deep), 1<<20); !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
	if _, _, err := plainRTF([]byte(`{\rtf1 too long}`), 2); !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
}
