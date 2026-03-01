package encoding

import (
	"fmt"

	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/transform"
)

// shiftJISEncoder encodes UTF-8 text to Shift_JIS for the TM-T88V printer.
// Shift_JIS is the standard Japanese encoding used by Epson TM-T88V printers.
type shiftJISEncoder struct{}

// NewShiftJISEncoder returns an Encoder that converts UTF-8 to Shift_JIS.
func NewShiftJISEncoder() Encoder {
	return &shiftJISEncoder{}
}

// Encode converts a UTF-8 string to Shift_JIS bytes.
// Returns an error if the string contains characters not representable in Shift_JIS.
func (e *shiftJISEncoder) Encode(s string) ([]byte, error) {
	if s == "" {
		return []byte{}, nil
	}

	encoded, _, err := transform.Bytes(japanese.ShiftJIS.NewEncoder(), []byte(s))
	if err != nil {
		return nil, fmt.Errorf("encoding: shift_jis conversion failed: %w", err)
	}

	return encoded, nil
}

// CodePage returns 255 to indicate Shift_JIS / Japanese character set.
// On TM-T88V, Japanese mode is selected separately; this value is a sentinel.
func (e *shiftJISEncoder) CodePage() byte {
	return 255
}
