package escpos

import (
	"bytes"
	"testing"
)

func TestRasterImage(t *testing.T) {
	t.Run("builds gs v 0 command", func(t *testing.T) {
		data := []byte{0x80, 0x40, 0x20, 0x10, 0x08, 0x04, 0x02, 0x01, 0xFF, 0x00, 0xAA, 0x55, 0xCC, 0x33, 0xF0, 0x0F}

		cmd := RasterImage(ImageModeNormal, 2, 8, data)
		expected := append([]byte{GS, 0x76, 0x30, 0x00, 0x02, 0x00, 0x08, 0x00}, data...)

		if !bytes.Equal(cmd.Bytes(), expected) {
			t.Fatalf("RasterImage() = %v, want %v", cmd.Bytes(), expected)
		}
		if len(cmd) != 8+len(data) {
			t.Fatalf("RasterImage() length = %d, want %d", len(cmd), 8+len(data))
		}
	})

	t.Run("encodes little-endian dimensions", func(t *testing.T) {
		cmd := RasterImage(ImageModeDoubleWidth, 0x0102, 0x0201, nil)
		expected := []byte{GS, 0x76, 0x30, 0x01, 0x02, 0x01, 0x01, 0x02}

		if !bytes.Equal(cmd.Bytes(), expected) {
			t.Fatalf("RasterImage() = %v, want %v", cmd.Bytes(), expected)
		}
	})

	t.Run("copies payload bytes", func(t *testing.T) {
		data := []byte{0xAA, 0x55}
		cmd := RasterImage(ImageModeDoubleHeight, 1, 2, data)
		data[0] = 0x00

		if cmd[8] != 0xAA {
			t.Fatalf("payload was not copied, cmd[8] = 0x%02X", cmd[8])
		}
	})
}

func TestNVImage(t *testing.T) {
	t.Run("builds fs q define command", func(t *testing.T) {
		data := []byte{0xF0, 0x0F, 0xAA, 0x55}
		cmd := NVDefine(0x0102, 0x0203, data)
		expected := append([]byte{FS, 0x71, 0x01, 0x02, 0x01, 0x03, 0x02}, data...)

		if !bytes.Equal(cmd.Bytes(), expected) {
			t.Fatalf("NVDefine() = %v, want %v", cmd.Bytes(), expected)
		}
		if len(cmd) != 7+len(data) {
			t.Fatalf("NVDefine() length = %d, want %d", len(cmd), 7+len(data))
		}
	})

	t.Run("builds fs p print command", func(t *testing.T) {
		cmd := NVPrint(3, ImageModeQuadruple)
		expected := []byte{FS, 0x70, 0x03, 0x03}

		if !bytes.Equal(cmd.Bytes(), expected) {
			t.Fatalf("NVPrint() = %v, want %v", cmd.Bytes(), expected)
		}
	})
}

func TestBitImage(t *testing.T) {
	t.Run("builds esc asterisk command", func(t *testing.T) {
		data := []byte{0x80, 0x00, 0x7F, 0xFF, 0x33, 0xCC}
		cmd := BitImage(BitImage24Double, 2, data)
		expected := append([]byte{ESC, 0x2A, 33, 0x02, 0x00}, data...)

		if !bytes.Equal(cmd.Bytes(), expected) {
			t.Fatalf("BitImage() = %v, want %v", cmd.Bytes(), expected)
		}
		if len(cmd) != 5+len(data) {
			t.Fatalf("BitImage() length = %d, want %d", len(cmd), 5+len(data))
		}
	})

	t.Run("encodes little-endian width", func(t *testing.T) {
		cmd := BitImage(BitImage8Single, 0x0201, nil)
		expected := []byte{ESC, 0x2A, 0x00, 0x01, 0x02}

		if !bytes.Equal(cmd.Bytes(), expected) {
			t.Fatalf("BitImage() = %v, want %v", cmd.Bytes(), expected)
		}
	})
}
