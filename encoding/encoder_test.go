package encoding

import (
	"bytes"
	"testing"
)

func TestShiftJIS(t *testing.T) {
	t.Run("JapaneseText", func(t *testing.T) {
		enc, err := NewEncoder("shift_jis")
		if err != nil {
			t.Fatalf("NewEncoder returned error: %v", err)
		}

		got, err := enc.Encode("こんにちは")
		if err != nil {
			t.Fatalf("Encode returned error: %v", err)
		}

		want := []byte{0x82, 0xb1, 0x82, 0xf1, 0x82, 0xc9, 0x82, 0xbf, 0x82, 0xcd}
		if !bytes.Equal(got, want) {
			t.Fatalf("unexpected bytes: got %v, want %v", got, want)
		}
	})

	t.Run("ASCIIPassthrough", func(t *testing.T) {
		enc := NewCodePageEncoder(0, "PC437")

		got, err := enc.Encode("ABC123")
		if err != nil {
			t.Fatalf("Encode returned error: %v", err)
		}

		want := []byte("ABC123")
		if !bytes.Equal(got, want) {
			t.Fatalf("unexpected bytes: got %v, want %v", got, want)
		}
	})

	t.Run("Alias", func(t *testing.T) {
		for _, name := range []string{"shiftjis", "sjis", "shift-jis"} {
			enc, err := NewEncoder(name)
			if err != nil {
				t.Fatalf("NewEncoder(%q) returned error: %v", name, err)
			}

			if enc.CodePage() != 255 {
				t.Fatalf("unexpected code page for %q: %d", name, enc.CodePage())
			}
		}
	})
}

func TestEncodingError(t *testing.T) {
	t.Run("UnsupportedCharacter", func(t *testing.T) {
		enc := NewCodePageEncoder(0, "PC437")

		if _, err := enc.Encode("こんにちは"); err == nil {
			t.Fatal("expected unsupported character error")
		}
	})

	t.Run("UnknownEncoderName", func(t *testing.T) {
		if _, err := NewEncoder("does-not-exist"); err == nil {
			t.Fatal("expected unknown encoder error")
		}
	})
}
