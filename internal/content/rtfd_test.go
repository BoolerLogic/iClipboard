package content

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

func rtfdNumber(n uint32) []byte { return binary.LittleEndian.AppendUint32(nil, n) }
func rtfdFile(data []byte) []byte {
	return append(append(rtfdNumber(1), rtfdNumber(uint32(len(data)))...), data...)
}

type rtfdTestEntry struct {
	name  string
	value []byte
}

func rtfdDirectory(entries ...rtfdTestEntry) []byte {
	data := append(rtfdNumber(3), rtfdNumber(uint32(len(entries)))...)
	for _, entry := range entries {
		data = append(data, rtfdNumber(uint32(len(entry.name)))...)
		data = append(data, entry.name...)
	}
	for _, entry := range entries {
		data = append(data, rtfdNumber(uint32(len(entry.value)))...)
	}
	for _, entry := range entries {
		data = append(data, entry.value...)
	}
	return data
}
func rtfdDocument(entries ...rtfdTestEntry) []byte {
	return append([]byte("rtfd\x00\x00\x00\x00"), rtfdDirectory(entries...)...)
}
func rtfdFixture(t testing.TB) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/live-text.rtfd")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestRTFDLiveTextTable(t *testing.T) {
	data := rtfdFixture(t)
	want := "Producto\tCantidad\nCaf\u00e9\t2\n"
	for _, mime := range []string{"", "application/octet-stream", "application/rtfd", "application/x-apple-rtfd", "text/rtfd"} {
		t.Run(mime, func(t *testing.T) {
			item, err := Parse(data, mime, 1<<20, 100)
			if err != nil {
				t.Fatal(err)
			}
			if item.Kind != "text" || item.MIME != "text/plain; charset=utf-8" || item.Extension() != ".txt" || string(item.Data) != want {
				t.Fatalf("unexpected result: %+v, %q", item, item.Data)
			}
		})
	}
	for _, wrapped := range []struct{ body, mime string }{
		{base64.StdEncoding.EncodeToString(data), "application/base64"},
		{"data:application/rtfd;base64," + base64.StdEncoding.EncodeToString(data), ""},
	} {
		item, err := Parse([]byte(wrapped.body), wrapped.mime, 1<<20, 100)
		if err != nil || string(item.Data) != want {
			t.Fatal("transport changed content", err)
		}
	}
	_, guess, prefix := Inspect(data)
	if !strings.Contains(guess, "RTFD") || len(prefix) != 32 {
		t.Fatal(guess, prefix)
	}
	if _, err := Parse(data, "", int64(len(data)-1), 100); !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
}

func TestRTFDPaddedBuffersAndAttachments(t *testing.T) {
	rtf := []byte(`{\rtf1 Text\u241? with attachment{\NeXTGraphic secret.png \width10\height20}}`)
	padded := append(rtfdNumber(1), rtfdNumber(0x80000000)...)
	padded = append(padded, rtfdNumber(uint32(len(rtf)))...)
	padded = append(padded, rtfdNumber(5)...)
	padded = append(padded, []byte("extra")...)
	padded = append(padded, rtf...)
	data := rtfdDocument(
		rtfdTestEntry{"secret.png", rtfdFile([]byte(`{\rtf1 Not the document}`))},
		rtfdTestEntry{"TXT.rtf", padded},
		rtfdTestEntry{"assets", rtfdDirectory(rtfdTestEntry{"child.bin", rtfdFile([]byte{0, 1, 2})})},
	)
	item, err := Parse(data, "", 1<<20, 100)
	if err != nil || string(item.Data) != "Text\u00f1 with attachment" {
		t.Fatalf("%q %v", item.Data, err)
	}
}

func TestRTFDRejectsEveryTruncatedPrefix(t *testing.T) {
	data := rtfdFixture(t)
	for length := 4; length < len(data); length++ {
		if _, err := Parse(data[:length], "application/rtfd", 1<<20, 100); err == nil {
			t.Fatalf("accepted truncated container of %d bytes", length)
		}
	}
}

func TestRTFDRejectsMalformedContainers(t *testing.T) {
	validFile := rtfdFile([]byte(`{\rtf1 Good}`))
	badBuffer := append(rtfdNumber(1), rtfdNumber(0xffffffff)...)
	badPadding := append(append(append(rtfdNumber(1), rtfdNumber(0x80000000)...), rtfdNumber(1)...), rtfdNumber(0xffffffff)...)
	badVersion := rtfdDocument(rtfdTestEntry{"TXT.rtf", validFile})
	badVersion[4] = 1
	cases := map[string][]byte{
		"version":                     badVersion,
		"non-directory root":          append([]byte("rtfd\x00\x00\x00\x00"), validFile...),
		"missing text":                rtfdDocument(rtfdTestEntry{"photo.png", validFile}),
		"RTF disguised as attachment": rtfdDocument(rtfdTestEntry{"assets", rtfdDirectory(rtfdTestEntry{"TXT.rtf", validFile})}),
		"duplicate text":              rtfdDocument(rtfdTestEntry{"TXT.rtf", validFile}, rtfdTestEntry{"txt.rtf", validFile}),
		"directory instead of text":   rtfdDocument(rtfdTestEntry{"TXT.rtf", rtfdDirectory()}),
		"path":                        rtfdDocument(rtfdTestEntry{"../TXT.rtf", validFile}),
		"windows path":                rtfdDocument(rtfdTestEntry{`..\TXT.rtf`, validFile}),
		"invalid name":                rtfdDocument(rtfdTestEntry{"TXT.rtf\x00", validFile}),
		"non-UTF8 name":               rtfdDocument(rtfdTestEntry{"\xff", validFile}),
		"not RTF":                     rtfdDocument(rtfdTestEntry{"TXT.rtf", rtfdFile([]byte("not RTF"))}),
		"invalid RTF":                 rtfdDocument(rtfdTestEntry{"TXT.rtf", rtfdFile([]byte(`{\rtf1 Missing brace`))}),
		"huge buffer":                 rtfdDocument(rtfdTestEntry{"TXT.rtf", badBuffer}),
		"huge padding":                rtfdDocument(rtfdTestEntry{"TXT.rtf", badPadding}),
		"unknown type":                rtfdDocument(rtfdTestEntry{"TXT.rtf", rtfdNumber(2)}),
		"trailing data":               append(rtfdFixture(t), []byte(`{\rtf1 Hidden}`)...),
		"extra buffer bytes":          rtfdDocument(rtfdTestEntry{"TXT.rtf", append(bytes.Clone(validFile), 0)}),
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(data, "", 1<<20, 100); err == nil {
				t.Fatal("accepted malformed RTFD")
			}
		})
	}
}

func TestRTFDResourceLimits(t *testing.T) {
	tooMany := append([]byte("rtfd\x00\x00\x00\x00"), rtfdNumber(3)...)
	tooMany = append(tooMany, rtfdNumber(maxRTFDEntries+1)...)
	if _, err := Parse(tooMany, "", 1<<20, 100); !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
	nested := rtfdDirectory()
	for range maxRTFDDepth {
		nested = rtfdDirectory(rtfdTestEntry{"directory", nested})
	}
	deep := rtfdDocument(rtfdTestEntry{"TXT.rtf", rtfdFile([]byte(`{\rtf1 OK}`))}, rtfdTestEntry{"assets", nested})
	if _, err := Parse(deep, "", 1<<20, 100); !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
}

func FuzzRTFD(f *testing.F) {
	f.Add(rtfdFixture(f))
	f.Add([]byte("rtfd"))
	f.Add(rtfdDocument(rtfdTestEntry{"TXT.rtf", rtfdFile([]byte(`{\rtf1\bin-1 invalid}`))}))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1<<20 {
			t.Skip()
		}
		_, matched, err := unwrapRTFD(data)
		if !matched || err != nil {
			return
		}
		item, err := Parse(data, "", 1<<20, 100)
		if err == nil && (item.Kind != "text" || !utf8.Valid(item.Data) || bytes.ContainsRune(item.Data, 0) || len(item.Data) > 1<<20) {
			t.Fatal("accepted invalid plain text")
		}
	})
}

func TestRTFDDoesNotConsumeOrdinaryText(t *testing.T) {
	for _, text := range []string{"rtfd", "rtfd is a container", "RTFD", "rtfdexample"} {
		for _, mime := range []string{"", "text/plain"} {
			item, err := Parse([]byte(text), mime, 1024, 100)
			if err != nil || string(item.Data) != text {
				t.Fatal("ordinary text mistaken for RTFD", err)
			}
		}
	}
}
