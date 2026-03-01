package encoding

import (
	"fmt"

	xencoding "golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/transform"
)

type codePageEncoder struct {
	codePage byte
	name     string
	encoding xencoding.Encoding
}

func NewCodePageEncoder(codePage byte, name string) Encoder {
	return &codePageEncoder{
		codePage: codePage,
		name:     name,
		encoding: encodingForCodePage(codePage),
	}
}

func (e *codePageEncoder) Encode(s string) ([]byte, error) {
	if s == "" {
		return []byte{}, nil
	}

	if e.encoding == nil {
		return nil, fmt.Errorf("encoding: no converter for code page %d (%s)", e.codePage, e.name)
	}

	encoded, _, err := transform.Bytes(e.encoding.NewEncoder(), []byte(s))
	if err != nil {
		return nil, fmt.Errorf("encoding: %s conversion failed: %w", e.name, err)
	}

	return encoded, nil
}

func (e *codePageEncoder) CodePage() byte {
	return e.codePage
}

func encodingForCodePage(codePage byte) xencoding.Encoding {
	switch codePage {
	case 0:
		return charmap.CodePage437
	case 1:
		return japanese.ShiftJIS
	case 2:
		return charmap.CodePage850
	case 19:
		return charmap.CodePage858
	default:
		return nil
	}
}
