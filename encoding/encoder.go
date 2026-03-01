package encoding

import (
	"fmt"
	"strings"
)

// Encoder converts UTF-8 strings to printer-compatible byte sequences.
type Encoder interface {
	// Encode converts a UTF-8 string to the target encoding.
	Encode(s string) ([]byte, error)
	// CodePage returns the ESC t code page number for this encoding.
	// Used with the ESC t command to select the character code table.
	CodePage() byte
}

// NewEncoder creates an Encoder by name.
// Supported names: "shift_jis", "shiftjis", "sjis",
//
//	"pc437", "pc850", "pc858", "katakana"
func NewEncoder(name string) (Encoder, error) {
	normalized := normalizeEncodingName(name)

	switch normalized {
	case "shiftjis", "sjis":
		return NewShiftJISEncoder(), nil
	case "pc437", "cp437":
		return NewCodePageEncoder(0, "PC437"), nil
	case "pc850", "cp850":
		return NewCodePageEncoder(2, "PC850"), nil
	case "pc858", "cp858":
		return NewCodePageEncoder(19, "PC858"), nil
	case "katakana":
		return NewCodePageEncoder(1, "Katakana"), nil
	default:
		return nil, fmt.Errorf("encoding: unsupported encoding %q", name)
	}
}

func normalizeEncodingName(name string) string {
	normalized := strings.ToLower(strings.TrimSpace(name))
	normalized = strings.ReplaceAll(normalized, "_", "")
	normalized = strings.ReplaceAll(normalized, "-", "")
	normalized = strings.ReplaceAll(normalized, " ", "")
	return normalized
}
