package content

import (
	"bytes"
	"encoding/base64"
	"errors"
	"golang.org/x/image/bmp"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestTextDoesNotGuessBase64(t *testing.T) {
	text := "aG9sYQ=="
	i, err := Parse([]byte(text), "text/plain", 1024, 100)
	if err != nil || i.Kind != "text" || string(i.Data) != text {
		t.Fatalf("%+v %v", i, err)
	}
	i, err = Parse([]byte(text), "application/base64", 1024, 100)
	if err != nil || string(i.Data) != "hola" {
		t.Fatalf("explicit base64: %+v %v", i, err)
	}
}
func TestImageValidationAndNormalization(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 3, 2))
	img.Set(1, 1, color.RGBA{R: 255, A: 255})
	var b bytes.Buffer
	_ = jpeg.Encode(&b, img, nil)
	i, err := Parse(b.Bytes(), "application/octet-stream", 4096, 6)
	if err != nil || i.MIME != "image/png" {
		t.Fatalf("%+v %v", i, err)
	}
	out, err := png.Decode(bytes.NewReader(i.Data))
	if err != nil || out.Bounds().Dx() != 3 {
		t.Fatal(err)
	}
	_, err = Parse(b.Bytes(), "image/jpeg", 4096, 5)
	if !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
	_, err = Parse([]byte("fake image"), "image/png", 4096, 100)
	if !errors.Is(err, ErrUnsupported) {
		t.Fatal(err)
	}
	uri := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
	i, err = Parse([]byte(uri), "", 4096, 6)
	if err != nil || i.Kind != "image" {
		t.Fatal(err)
	}
}
func TestRejectsBinaryAndOversize(t *testing.T) {
	for _, data := range [][]byte{{0xff, 0xff}, {0, 1, 2}} {
		if _, err := Parse(data, "", 1024, 100); err == nil {
			t.Fatal("accepted binary")
		}
	}
	if _, err := Parse([]byte("too long"), "text/plain", 3, 100); !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
}

func TestRejectsCodecsRegisteredByOtherPackages(t *testing.T) {
	var b bytes.Buffer
	if err := bmp.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(b.Bytes(), "image/bmp", 4096, 100); !errors.Is(err, ErrUnsupported) {
		t.Fatal("accepted an unsupported globally registered codec", err)
	}
}
