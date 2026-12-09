package content

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

var errInvalidRTFD = errors.New("invalid RTFD document")

// Flat RTFD is a serialized Apple FileWrapper, not an RTF stream or a ZIP.
// Header: "rtfd", zero (u32 LE), then a directory value. Directory values
// contain a tag (3), count, length-prefixed UTF-8 keys, entry sizes and values.
// Buffer values use tag 1 and a length, optionally preceded by padding metadata.
// Only the root TXT.rtf is selected; attachments and metadata are never opened,
// expanded, executed or written to disk. Unknown wrapper variants fail closed.
// See Apple's FileWrapper.serializedRepresentation documentation.
const (
	maxRTFDEntries = 4096
	maxRTFDDepth   = 32
	maxRTFDName    = 4096
)

type rtfdReader struct {
	remainingEntries int
	rtf              []byte
}

func isFlatRTFD(data []byte) bool {
	return bytes.HasPrefix(data, []byte("rtfd\x00\x00\x00\x00"))
}

func unwrapRTFD(data []byte) ([]byte, bool, error) {
	if !isFlatRTFD(data) {
		return data, false, nil
	}
	if len(data) < 12 || binary.LittleEndian.Uint32(data[4:8]) != 0 {
		return nil, true, fmt.Errorf("%w: invalid header", errInvalidRTFD)
	}
	r := rtfdReader{remainingEntries: maxRTFDEntries}
	if err := r.directory(data[8:], 0); err != nil {
		return nil, true, err
	}
	if r.rtf == nil {
		return nil, true, fmt.Errorf("%w: missing TXT.rtf", errInvalidRTFD)
	}
	if !bytes.HasPrefix(bytes.TrimSpace(r.rtf), []byte("{\\rtf")) {
		return nil, true, fmt.Errorf("%w: TXT.rtf is not RTF", errInvalidRTFD)
	}
	return r.rtf, true, nil
}

func (r *rtfdReader) directory(data []byte, depth int) error {
	if depth >= maxRTFDDepth {
		return fmt.Errorf("%w: RTFD nesting limit", ErrTooLarge)
	}
	if len(data) < 8 || binary.LittleEndian.Uint32(data[:4]) != 3 {
		return fmt.Errorf("%w: expected directory", errInvalidRTFD)
	}
	count := binary.LittleEndian.Uint32(data[4:8])
	if uint64(count) > uint64(r.remainingEntries) {
		return fmt.Errorf("%w: RTFD entry limit", ErrTooLarge)
	}
	// Each entry needs at least a key length, a nonempty key, a size and a
	// value tag. Check against the actual bytes before allocating anything.
	if uint64(count)*13 > uint64(len(data)-8) {
		return fmt.Errorf("%w: truncated directory", errInvalidRTFD)
	}
	r.remainingEntries -= int(count)
	keys := make([]string, 0, int(count))
	seen := make(map[string]bool, int(count))
	offset := 8
	for range count {
		if len(data)-offset < 4 {
			return fmt.Errorf("%w: missing filename length", errInvalidRTFD)
		}
		size := binary.LittleEndian.Uint32(data[offset : offset+4])
		offset += 4
		if size == 0 || size > maxRTFDName || uint64(size) > uint64(len(data)-offset) {
			return fmt.Errorf("%w: invalid filename length", errInvalidRTFD)
		}
		name := data[offset : offset+int(size)]
		offset += int(size)
		if !utf8.Valid(name) || bytes.ContainsAny(name, "/\\\x00") || string(name) == ".." {
			return fmt.Errorf("%w: invalid filename", errInvalidRTFD)
		}
		key := strings.ToLower(string(name))
		if seen[key] {
			return fmt.Errorf("%w: duplicate filename", errInvalidRTFD)
		}
		seen[key] = true
		keys = append(keys, key)
	}
	if uint64(count)*4 > uint64(len(data)-offset) {
		return fmt.Errorf("%w: truncated size table", errInvalidRTFD)
	}
	sizes := data[offset : offset+int(count)*4]
	offset += len(sizes)
	for index, key := range keys {
		size := binary.LittleEndian.Uint32(sizes[index*4 : index*4+4])
		if size < 4 || uint64(size) > uint64(len(data)-offset) {
			return fmt.Errorf("%w: invalid entry size", errInvalidRTFD)
		}
		value := data[offset : offset+int(size)]
		offset += int(size)
		switch binary.LittleEndian.Uint32(value[:4]) {
		case 1:
			buffer, err := rtfdBuffer(value[4:])
			if err != nil {
				return err
			}
			if depth == 0 && key == "txt.rtf" {
				r.rtf = buffer
			}
		case 3:
			if depth == 0 && key == "txt.rtf" {
				return fmt.Errorf("%w: TXT.rtf must be a regular file", errInvalidRTFD)
			}
			if err := r.directory(value, depth+1); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%w: unsupported entry type", errInvalidRTFD)
		}
	}
	if offset != len(data) {
		return fmt.Errorf("%w: trailing directory data", errInvalidRTFD)
	}
	return nil
}

func rtfdBuffer(data []byte) ([]byte, error) {
	if len(data) < 4 {
		return nil, fmt.Errorf("%w: missing buffer length", errInvalidRTFD)
	}
	size := binary.LittleEndian.Uint32(data[:4])
	offset := 4
	if size == 0x80000000 {
		if len(data) < 12 {
			return nil, fmt.Errorf("%w: truncated padded buffer", errInvalidRTFD)
		}
		size = binary.LittleEndian.Uint32(data[4:8])
		padding := binary.LittleEndian.Uint32(data[8:12])
		if uint64(padding) > uint64(len(data)-12) {
			return nil, fmt.Errorf("%w: invalid buffer padding", errInvalidRTFD)
		}
		offset = 12 + int(padding)
	}
	if uint64(size) != uint64(len(data)-offset) {
		return nil, fmt.Errorf("%w: inconsistent buffer length", errInvalidRTFD)
	}
	return data[offset:], nil
}
