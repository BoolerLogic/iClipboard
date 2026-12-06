package content

import (
	"bytes"
	"encoding/hex"
	"strings"
	"unicode/utf16"

	"golang.org/x/text/encoding/charmap"
)

// plainRTF extracts visible text from clipboard RTF. It ignores formatting
// groups and embedded objects; it never interprets or executes RTF fields.
func plainRTF(src []byte) ([]byte, bool) {
	if !bytes.HasPrefix(bytes.TrimSpace(src), []byte("{\\rtf")) {
		return src, false
	}
	type state struct {
		skip bool
		uc   int
	}
	cur := state{uc: 1}
	stack := make([]state, 0, 16)
	var out strings.Builder
	var skipFallback int
	var highSurrogate rune
	for i := 0; i < len(src); {
		c := src[i]
		switch c {
		case '{':
			stack = append(stack, cur)
			i++
		case '}':
			if len(stack) == 0 {
				return nil, true
			}
			cur = stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			i++
		case '\\':
			i++
			if i >= len(src) {
				return nil, true
			}
			if src[i] == '\\' || src[i] == '{' || src[i] == '}' {
				if skipFallback > 0 {
					skipFallback--
				} else if !cur.skip {
					out.WriteByte(src[i])
				}
				i++
				continue
			}
			if src[i] == '\'' {
				if i+2 >= len(src) {
					return nil, true
				}
				var b [1]byte
				if _, err := hex.Decode(b[:], src[i+1:i+3]); err != nil {
					return nil, true
				}
				if skipFallback > 0 {
					skipFallback--
				} else if !cur.skip {
					decoded, err := charmap.Windows1252.NewDecoder().Bytes(b[:])
					if err != nil {
						return nil, true
					}
					out.Write(decoded)
				}
				i += 3
				continue
			}
			if !((src[i] >= 'a' && src[i] <= 'z') || (src[i] >= 'A' && src[i] <= 'Z')) {
				sym := src[i]
				i++
				if sym == '*' {
					cur.skip = true
					continue
				}
				if skipFallback > 0 {
					skipFallback--
					continue
				}
				if cur.skip {
					continue
				}
				switch sym {
				case '~':
					out.WriteRune('\u00a0')
				case '_':
					out.WriteRune('\u2011')
				case '-':
				case '\n', '\r':
				}
				continue
			}
			start := i
			for i < len(src) && ((src[i] >= 'a' && src[i] <= 'z') || (src[i] >= 'A' && src[i] <= 'Z')) {
				i++
			}
			word := string(src[start:i])
			negative := false
			if i < len(src) && src[i] == '-' {
				negative = true
				i++
			}
			numStart := i
			for i < len(src) && src[i] >= '0' && src[i] <= '9' {
				i++
			}
			num := 0
			if i > numStart {
				for _, d := range src[numStart:i] {
					num = num*10 + int(d-'0')
				}
				if negative {
					num = -num
				}
			}
			if i < len(src) && src[i] == ' ' {
				i++
			}
			switch word {
			case "fonttbl", "colortbl", "stylesheet", "info", "pict", "object", "header", "footer", "generator", "datastore", "themedata", "colorschememapping", "xmlopen", "xmlclose", "fldinst":
				cur.skip = true
			case "uc":
				cur.uc = max(0, min(num, 16))
			case "u":
				if skipFallback > 0 {
					skipFallback = 0
				}
				if !cur.skip {
					r := rune(uint16(int16(num)))
					if r >= 0xD800 && r <= 0xDBFF {
						highSurrogate = r
					} else if r >= 0xDC00 && r <= 0xDFFF && highSurrogate != 0 {
						out.WriteRune(utf16.DecodeRune(highSurrogate, r))
						highSurrogate = 0
					} else {
						if highSurrogate != 0 {
							out.WriteRune('\uFFFD')
							highSurrogate = 0
						}
						out.WriteRune(r)
					}
				}
				skipFallback = cur.uc
			case "par", "line":
				if !cur.skip {
					out.WriteByte('\n')
				}
			case "tab":
				if !cur.skip {
					out.WriteByte('\t')
				}
			case "emdash":
				if !cur.skip {
					out.WriteRune('\u2014')
				}
			case "endash":
				if !cur.skip {
					out.WriteRune('\u2013')
				}
			case "lquote":
				if !cur.skip {
					out.WriteRune('\u2018')
				}
			case "rquote":
				if !cur.skip {
					out.WriteRune('\u2019')
				}
			case "ldblquote":
				if !cur.skip {
					out.WriteRune('\u201c')
				}
			case "rdblquote":
				if !cur.skip {
					out.WriteRune('\u201d')
				}
			case "bullet":
				if !cur.skip {
					out.WriteRune('\u2022')
				}
			case "bin":
				i += min(num, len(src)-i)
			}
		case '\r', '\n':
			i++
		default:
			if skipFallback > 0 {
				skipFallback--
			} else if !cur.skip {
				out.WriteByte(c)
			}
			i++
		}
	}
	if len(stack) != 0 {
		return nil, true
	}
	return []byte(out.String()), true
}
