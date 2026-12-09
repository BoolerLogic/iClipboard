package content

import (
	"bytes"
	"encoding/hex"
	"errors"
	"unicode/utf16"

	"golang.org/x/text/encoding/charmap"
)

var errInvalidRTF = errors.New("invalid RTF document")

// plainRTF extracts visible text from clipboard RTF. It ignores formatting
// groups and embedded objects; it never interprets or executes RTF fields.
func plainRTF(src []byte, maxBytes int64) ([]byte, bool, error) {
	src = bytes.TrimSpace(src)
	if !bytes.HasPrefix(src, []byte("{\\rtf")) {
		return src, false, nil
	}
	if !bytes.HasPrefix(src, []byte("{\\rtf1")) || len(src) < 7 || src[6] >= '0' && src[6] <= '9' {
		return nil, true, errInvalidRTF
	}
	type state struct {
		skip bool
		uc   int
	}
	cur := state{uc: 1}
	stack := make([]state, 0, 16)
	var out bytes.Buffer
	var skipFallback int
	var highSurrogate rune
	for i := 0; i < len(src); {
		if int64(out.Len()) > maxBytes {
			return nil, true, ErrTooLarge
		}
		c := src[i]
		switch c {
		case '{':
			if len(stack) >= 256 {
				return nil, true, ErrTooLarge
			}
			stack = append(stack, cur)
			i++
		case '}':
			if len(stack) == 0 {
				return nil, true, errInvalidRTF
			}
			cur = stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			i++
			if len(stack) == 0 && i != len(src) {
				return nil, true, errInvalidRTF
			}
		case '\\':
			i++
			if i >= len(src) {
				return nil, true, errInvalidRTF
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
					return nil, true, errInvalidRTF
				}
				var b [1]byte
				if _, err := hex.Decode(b[:], src[i+1:i+3]); err != nil {
					return nil, true, errInvalidRTF
				}
				if skipFallback > 0 {
					skipFallback--
				} else if !cur.skip {
					decoded, err := charmap.Windows1252.NewDecoder().Bytes(b[:])
					if err != nil {
						return nil, true, errInvalidRTF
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
					out.WriteByte('\n')
					if sym == '\r' && i < len(src) && src[i] == '\n' {
						i++
					}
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
			hasNumber := i > numStart
			num := 0
			if hasNumber {
				for _, d := range src[numStart:i] {
					digit := int(d - '0')
					if num > (2147483647-digit)/10 {
						return nil, true, errInvalidRTF
					}
					num = num*10 + digit
				}
				if negative {
					num = -num
				}
			}
			if i < len(src) && src[i] == ' ' {
				i++
			}
			switch word {
			case "fonttbl", "colortbl", "stylesheet", "info", "pict", "object", "header", "footer", "generator", "datastore", "themedata", "colorschememapping", "xmlopen", "xmlclose", "fldinst", "filetbl", "listtable", "listoverridetable", "NeXTGraphic":
				cur.skip = true
			case "uc":
				if !hasNumber || num < 0 || num > 16 {
					return nil, true, errInvalidRTF
				}
				cur.uc = num
			case "u":
				if !hasNumber || num < -32768 || num > 65535 {
					return nil, true, errInvalidRTF
				}
				if skipFallback > 0 {
					skipFallback = 0
				}
				if !cur.skip {
					r := rune(uint16(int16(num)))
					if r >= 0xD800 && r <= 0xDBFF {
						if highSurrogate != 0 {
							out.WriteRune('\uFFFD')
						}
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
			case "row", "nestrow":
				if !cur.skip {
					if out.Len() > 0 && out.Bytes()[out.Len()-1] == '\t' {
						out.Truncate(out.Len() - 1)
					}
					out.WriteByte('\n')
				}
			case "par", "line":
				if !cur.skip {
					out.WriteByte('\n')
				}
			case "tab", "cell", "nestcell":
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
				if !hasNumber || num < 0 || num > len(src)-i {
					return nil, true, errInvalidRTF
				}
				i += num
			}
		case '\r', '\n':
			i++
		default:
			if skipFallback > 0 {
				skipFallback--
			} else if !cur.skip {
				if highSurrogate != 0 {
					out.WriteRune('\uFFFD')
					highSurrogate = 0
				}
				out.WriteByte(c)
			}
			i++
		}
	}
	if len(stack) != 0 {
		return nil, true, errInvalidRTF
	}
	if highSurrogate != 0 {
		out.WriteRune('\uFFFD')
	}
	if int64(out.Len()) > maxBytes {
		return nil, true, ErrTooLarge
	}
	return out.Bytes(), true, nil
}
