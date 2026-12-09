// Package content validates untrusted input before touching the desktop or filesystem.
package content

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gen2brain/h265/heic"
)

var ErrTooLarge = errors.New("content exceeds configured limit")
var ErrUnsupported = errors.New("unsupported content; send UTF-8 text or PNG/JPEG/GIF/HEIC image")

// Inspect reports safe diagnostics about a payload without exposing its contents.
// The prefix is limited to 16 bytes and is intended for opt-in troubleshooting.
func Inspect(data []byte) (detected, guess, prefix string) {
	detected = http.DetectContentType(data)
	guess = detected
	if isFlatRTFD(data) {
		guess = "application/x-apple-rtfd (flattened RTFD)"
	} else if len(data) >= 12 && string(data[4:8]) == "ftyp" {
		brand := strings.TrimRight(string(data[8:12]), "\x00 ")
		switch {
		case strings.HasPrefix(brand, "hei"), brand == "mif1", brand == "msf1":
			guess = "image/heif (ISO BMFF, brand " + brand + ")"
		case brand == "avif" || brand == "avis":
			guess = "image/avif (ISO BMFF, brand " + brand + ")"
		default:
			guess = "ISO BMFF (brand " + brand + ")"
		}
	} else if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		guess = "image/webp"
	} else if len(data) >= 4 && (string(data[:4]) == "II*\x00" || string(data[:4]) == "MM\x00*") {
		guess = "image/tiff"
	} else if len(data) >= 2 && string(data[:2]) == "BM" {
		guess = "image/bmp"
	}
	if len(data) > 16 {
		data = data[:16]
	}
	prefix = hex.EncodeToString(data)
	return detected, guess, prefix
}

type Item struct {
	Kind string `json:"kind"`
	MIME string `json:"mime"`
	Data []byte `json:"-"`
}

func (i Item) Extension() string {
	if i.Kind == "image" {
		return ".png"
	}
	return ".txt"
}

// Parse only attempts bare base64 decoding when explicitly requested. A data URI is explicit too.
func Parse(data []byte, mime string, maxBytes, maxPixels int64) (Item, error) {
	if int64(len(data)) > maxBytes {
		return Item{}, ErrTooLarge
	}
	mime = strings.ToLower(strings.TrimSpace(strings.Split(mime, ";")[0]))
	if mime == "application/base64" || (mime != "text/plain" && bytes.HasPrefix(data, []byte("data:"))) {
		s := string(data)
		if strings.HasPrefix(s, "data:") {
			header, body, ok := strings.Cut(s, ",")
			if !ok || !strings.HasSuffix(header, ";base64") {
				return Item{}, errors.New("invalid base64 data URI")
			}
			mime = strings.TrimSuffix(strings.TrimPrefix(header, "data:"), ";base64")
			s = body
		} else {
			mime = ""
		}
		decoded, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return Item{}, errors.New("invalid base64")
		}
		return Parse(decoded, mime, maxBytes, maxPixels)
	}
	if rtf, matched, err := unwrapRTFD(data); matched {
		if err != nil {
			return Item{}, err
		}
		data = rtf
	}
	if text, ok, err := plainRTF(data, maxBytes); ok {
		if err != nil {
			return Item{}, err
		}
		if !utf8.Valid(text) || bytes.ContainsRune(text, 0) {
			return Item{}, errors.New("invalid RTF text")
		}
		if int64(len(text)) > maxBytes {
			return Item{}, ErrTooLarge
		}
		return Item{Kind: "text", MIME: "text/plain; charset=utf-8", Data: text}, nil
	}
	sniff := http.DetectContentType(data)
	if strings.HasPrefix(sniff, "image/") || strings.HasPrefix(mime, "image/") || isHEIC(data) {
		// Other packages may register additional global image decoders. Only call
		// our explicitly supported decoders for network input.
		var decodeConfig func(io.Reader) (image.Config, error)
		var decode func(io.Reader) (image.Image, error)
		switch sniff {
		case "application/octet-stream":
			if !isHEIC(data) {
				return Item{}, ErrUnsupported
			}
			cfg, err := heic.DecodeConfig(bytes.NewReader(data))
			if err != nil {
				return Item{}, ErrUnsupported
			}
			if cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width) > maxPixels/int64(cfg.Height) {
				return Item{}, fmt.Errorf("%w: image resolution", ErrTooLarge)
			}
			img, err := heic.Decode(bytes.NewReader(data), heic.Options{AutoRotate: true, FrameSizeLimit: int(maxPixels), Threads: 1})
			if err != nil {
				return Item{}, errors.New("invalid or unsupported HEIC image")
			}
			var out bytes.Buffer
			if err = png.Encode(&out, img); err != nil {
				return Item{}, err
			}
			if int64(out.Len()) > maxBytes {
				return Item{}, ErrTooLarge
			}
			return Item{Kind: "image", MIME: "image/png", Data: out.Bytes()}, nil
		case "image/png":
			decodeConfig = png.DecodeConfig
			decode = png.Decode
		case "image/jpeg":
			decodeConfig = jpeg.DecodeConfig
			decode = jpeg.Decode
		case "image/gif":
			decodeConfig = gif.DecodeConfig
			decode = gif.Decode
		default:
			return Item{}, ErrUnsupported
		}
		cfg, err := decodeConfig(bytes.NewReader(data))
		if err != nil {
			return Item{}, ErrUnsupported
		}
		if cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width) > maxPixels/int64(cfg.Height) {
			return Item{}, fmt.Errorf("%w: image resolution", ErrTooLarge)
		}
		img, err := decode(bytes.NewReader(data))
		if err != nil {
			return Item{}, errors.New("invalid image")
		}
		var out bytes.Buffer
		if err = png.Encode(&out, img); err != nil {
			return Item{}, err
		}
		if int64(out.Len()) > maxBytes {
			return Item{}, ErrTooLarge
		}
		return Item{Kind: "image", MIME: "image/png", Data: out.Bytes()}, nil
	}
	if mime != "" && mime != "text/plain" && mime != "application/octet-stream" {
		return Item{}, ErrUnsupported
	}
	if !utf8.Valid(data) || bytes.ContainsRune(data, 0) || strings.HasPrefix(sniff, "application/") && len(data) > 0 {
		return Item{}, ErrUnsupported
	}
	return Item{Kind: "text", MIME: "text/plain; charset=utf-8", Data: bytes.Clone(data)}, nil
}

func isHEIC(data []byte) bool {
	if len(data) < 12 || string(data[4:8]) != "ftyp" {
		return false
	}
	brand := string(data[8:12])
	switch brand {
	case "heic", "heix", "hevc", "hevx", "heim", "heis", "hevm", "hevs", "mif1", "msf1":
		return true
	default:
		return false
	}
}
