package escpos

import (
	"bytes"
	"testing"
)

// TestCommandControlBytes verifies control character constant values.
func TestCommandControlBytes(t *testing.T) {
	tests := []struct {
		name     string
		got      byte
		expected byte
	}{
		{"NUL", NUL, 0x00},
		{"EOT", EOT, 0x04},
		{"HT", HT, 0x09},
		{"LF", LF, 0x0A},
		{"FF", FF, 0x0C},
		{"CR", CR, 0x0D},
		{"DLE", DLE, 0x10},
		{"DC4", DC4, 0x14},
		{"CAN", CAN, 0x18},
		{"ESC", ESC, 0x1B},
		{"FS", FS, 0x1C},
		{"GS", GS, 0x1D},
		{"US", US, 0x1F},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Errorf("%s = 0x%02X, want 0x%02X", tt.name, tt.got, tt.expected)
			}
		})
	}
}

// TestCommandAlignment verifies alignment constant values.
func TestCommandAlignment(t *testing.T) {
	if AlignLeft != 0 {
		t.Errorf("AlignLeft = %d, want 0", AlignLeft)
	}
	if AlignCenter != 1 {
		t.Errorf("AlignCenter = %d, want 1", AlignCenter)
	}
	if AlignRight != 2 {
		t.Errorf("AlignRight = %d, want 2", AlignRight)
	}
}

// TestCommandFont verifies font constant values.
func TestCommandFont(t *testing.T) {
	if FontA != 0 {
		t.Errorf("FontA = %d, want 0", FontA)
	}
	if FontB != 1 {
		t.Errorf("FontB = %d, want 1", FontB)
	}
	if FontC != 2 {
		t.Errorf("FontC = %d, want 2", FontC)
	}
}

// TestCommandUnderline verifies underline mode constant values.
func TestCommandUnderline(t *testing.T) {
	if UnderlineOff != 0 {
		t.Errorf("UnderlineOff = %d, want 0", UnderlineOff)
	}
	if UnderlineOneDot != 1 {
		t.Errorf("UnderlineOneDot = %d, want 1", UnderlineOneDot)
	}
	if UnderlineTwoDot != 2 {
		t.Errorf("UnderlineTwoDot = %d, want 2", UnderlineTwoDot)
	}
}

// TestCommandBarcodeSystem verifies barcode system constant values.
func TestCommandBarcodeSystem(t *testing.T) {
	tests := []struct {
		name     string
		got      BarcodeSystem
		expected BarcodeSystem
	}{
		{"BarcodeUPCA", BarcodeUPCA, 0},
		{"BarcodeUPCE", BarcodeUPCE, 1},
		{"BarcodeEAN13", BarcodeEAN13, 2},
		{"BarcodeEAN8", BarcodeEAN8, 3},
		{"BarcodeCODE39", BarcodeCODE39, 4},
		{"BarcodeITF", BarcodeITF, 5},
		{"BarcodeCODABAR", BarcodeCODABAR, 6},
		{"BarcodeCODE93", BarcodeCODE93, 72},
		{"BarcodeCODE128", BarcodeCODE128, 73},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Errorf("%s = %d, want %d", tt.name, tt.got, tt.expected)
			}
		})
	}
}

// TestCommandHRIPosition verifies HRI position constant values.
func TestCommandHRIPosition(t *testing.T) {
	if HRINone != 0 {
		t.Errorf("HRINone = %d, want 0", HRINone)
	}
	if HRIAbove != 1 {
		t.Errorf("HRIAbove = %d, want 1", HRIAbove)
	}
	if HRIBelow != 2 {
		t.Errorf("HRIBelow = %d, want 2", HRIBelow)
	}
	if HRIBoth != 3 {
		t.Errorf("HRIBoth = %d, want 3", HRIBoth)
	}
}

// TestCommandQRModel verifies QR model constant values.
func TestCommandQRModel(t *testing.T) {
	if QRModel1 != 1 {
		t.Errorf("QRModel1 = %d, want 1", QRModel1)
	}
	if QRModel2 != 2 {
		t.Errorf("QRModel2 = %d, want 2", QRModel2)
	}
}

// TestCommandQRErrorCorrection verifies QR error correction constant values.
func TestCommandQRErrorCorrection(t *testing.T) {
	if QRECL != 48 {
		t.Errorf("QRECL = %d, want 48", QRECL)
	}
	if QRECM != 49 {
		t.Errorf("QRECM = %d, want 49", QRECM)
	}
	if QRECQ != 50 {
		t.Errorf("QRECQ = %d, want 50", QRECQ)
	}
	if QRECH != 51 {
		t.Errorf("QRECH = %d, want 51", QRECH)
	}
}

// TestCommandCutMode verifies cut mode constant values.
func TestCommandCutMode(t *testing.T) {
	if CutFull != 0 {
		t.Errorf("CutFull = %d, want 0", CutFull)
	}
	if CutPartial != 1 {
		t.Errorf("CutPartial = %d, want 1", CutPartial)
	}
	if CutFeedFull != 65 {
		t.Errorf("CutFeedFull = %d, want 65", CutFeedFull)
	}
	if CutFeedPartial != 66 {
		t.Errorf("CutFeedPartial = %d, want 66", CutFeedPartial)
	}
}

// TestCommandDrawerPin verifies drawer pin constant values.
func TestCommandDrawerPin(t *testing.T) {
	if DrawerPin2 != 0 {
		t.Errorf("DrawerPin2 = %d, want 0", DrawerPin2)
	}
	if DrawerPin5 != 1 {
		t.Errorf("DrawerPin5 = %d, want 1", DrawerPin5)
	}
}

// TestCommandImageMode verifies image mode constant values.
func TestCommandImageMode(t *testing.T) {
	if ImageModeNormal != 0 {
		t.Errorf("ImageModeNormal = %d, want 0", ImageModeNormal)
	}
	if ImageModeDoubleWidth != 1 {
		t.Errorf("ImageModeDoubleWidth = %d, want 1", ImageModeDoubleWidth)
	}
	if ImageModeDoubleHeight != 2 {
		t.Errorf("ImageModeDoubleHeight = %d, want 2", ImageModeDoubleHeight)
	}
	if ImageModeQuadruple != 3 {
		t.Errorf("ImageModeQuadruple = %d, want 3", ImageModeQuadruple)
	}
}

// TestCommandCmdBytes verifies Cmd.Bytes() returns the correct slice.
func TestCommandCmdBytes(t *testing.T) {
	cmd := Cmd{ESC, 0x40}
	got := cmd.Bytes()
	expected := []byte{0x1B, 0x40}

	if !bytes.Equal(got, expected) {
		t.Errorf("Cmd.Bytes() = %v, want %v", got, expected)
	}
}

// TestCommandCmdAppend verifies Cmd.Append() works correctly.
func TestCommandCmdAppend(t *testing.T) {
	backing := []byte{ESC, 0x00, 0x00, 0x00}
	cmd := Cmd(backing[:1])
	cmd2 := cmd.Append(0x40, 0x01)

	if len(cmd) != 1 {
		t.Errorf("original Cmd length = %d, want 1", len(cmd))
	}

	if backing[1] != 0x00 || backing[2] != 0x00 {
		t.Fatalf("Append mutated original backing array: %v", backing)
	}

	expected := []byte{0x1B, 0x40, 0x01}
	if !bytes.Equal(cmd2.Bytes(), expected) {
		t.Errorf("Cmd.Append() = %v, want %v", cmd2.Bytes(), expected)
	}
}

// TestCommandCmdAppendEmpty verifies Cmd.Append() with no bytes.
func TestCommandCmdAppendEmpty(t *testing.T) {
	cmd := Cmd{LF}
	cmd2 := cmd.Append()

	if !bytes.Equal(cmd2.Bytes(), []byte{0x0A}) {
		t.Errorf("Cmd.Append() with no args = %v, want %v", cmd2.Bytes(), []byte{0x0A})
	}
}

// TestCommandCmdNilBytes verifies nil Cmd.Bytes() returns empty-like slice.
func TestCommandCmdNilBytes(t *testing.T) {
	var cmd Cmd
	got := cmd.Bytes()
	// bytes.Equal(nil, nil) is true, and bytes.Equal(nil, []byte{}) is true
	if got != nil && len(got) != 0 {
		t.Errorf("nil Cmd.Bytes() = %v, want nil or empty", got)
	}
}
