package escpos

import (
	"bytes"
	"testing"
)

func TestBarcodeCommands(t *testing.T) {
	tests := []struct {
		name string
		got  Cmd
		want []byte
	}{
		{
			name: "SetBarcodeWidth",
			got:  SetBarcodeWidth(3),
			want: []byte{GS, 'w', 3},
		},
		{
			name: "SetBarcodeHeight",
			got:  SetBarcodeHeight(80),
			want: []byte{GS, 'h', 80},
		},
		{
			name: "SetHRIPosition",
			got:  SetHRIPosition(HRIBelow),
			want: []byte{GS, 'H', byte(HRIBelow)},
		},
		{
			name: "SetHRIFont",
			got:  SetHRIFont(FontB),
			want: []byte{GS, 'f', byte(FontB)},
		},
		{
			name: "PrintBarcodeNULTerminated",
			got:  PrintBarcode(BarcodeEAN13, []byte("12345")),
			want: []byte{GS, 'k', byte(BarcodeEAN13), '1', '2', '3', '4', '5', NUL},
		},
		{
			name: "PrintBarcodeLengthPrefixed",
			got:  PrintBarcode(BarcodeCODE128, []byte("ABC")),
			want: []byte{GS, 'k', byte(BarcodeCODE128), 3, 'A', 'B', 'C'},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !bytes.Equal(tt.got.Bytes(), tt.want) {
				t.Fatalf("%s = %v, want %v", tt.name, tt.got.Bytes(), tt.want)
			}
		})
	}
}

func TestBarcodeLengthPrefixedDataLimit(t *testing.T) {
	data := bytes.Repeat([]byte{'X'}, 300)
	got := PrintBarcode(BarcodeCODE128, data).Bytes()

	if len(got) != 4+255 {
		t.Fatalf("length = %d, want %d", len(got), 259)
	}

	if got[3] != 255 {
		t.Fatalf("n = %d, want 255", got[3])
	}

	for i := 4; i < len(got); i++ {
		if got[i] != 'X' {
			t.Fatalf("data[%d] = %d, want %d", i-4, got[i], 'X')
		}
	}
}

func TestQRCodeCommands(t *testing.T) {
	tests := []struct {
		name string
		got  Cmd
		want []byte
	}{
		{
			name: "SetQRModel",
			got:  SetQRModel(QRModel2),
			want: []byte{GS, '(', 'k', 4, 0, 49, 65, 50, 0},
		},
		{
			name: "SetQRSize",
			got:  SetQRSize(6),
			want: []byte{GS, '(', 'k', 3, 0, 49, 67, 6},
		},
		{
			name: "SetQRErrorCorrection",
			got:  SetQRErrorCorrection(QRECM),
			want: []byte{GS, '(', 'k', 3, 0, 49, 69, 49},
		},
		{
			name: "StoreQRData",
			got:  StoreQRData([]byte("AB")),
			want: []byte{GS, '(', 'k', 5, 0, 49, 80, 48, 'A', 'B'},
		},
		{
			name: "PrintQR",
			got:  PrintQR(),
			want: []byte{GS, '(', 'k', 3, 0, 49, 81, 48},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !bytes.Equal(tt.got.Bytes(), tt.want) {
				t.Fatalf("%s = %v, want %v", tt.name, tt.got.Bytes(), tt.want)
			}
			assertGSParenKPacketLengths(t, tt.got.Bytes())
		})
	}
}

func TestQRCodeFlow(t *testing.T) {
	got := BuildQRCode(QRModel2, 4, QRECH, []byte("OK")).Bytes()
	want := []byte{
		GS, '(', 'k', 4, 0, 49, 65, 50, 0,
		GS, '(', 'k', 3, 0, 49, 67, 4,
		GS, '(', 'k', 3, 0, 49, 69, 51,
		GS, '(', 'k', 5, 0, 49, 80, 48, 'O', 'K',
		GS, '(', 'k', 3, 0, 49, 81, 48,
	}

	if !bytes.Equal(got, want) {
		t.Fatalf("BuildQRCode = %v, want %v", got, want)
	}

	assertGSParenKPacketLengths(t, got)
}

func TestPDF417Commands(t *testing.T) {
	tests := []struct {
		name string
		got  Cmd
		want []byte
	}{
		{
			name: "SetPDF417Columns",
			got:  SetPDF417Columns(0),
			want: []byte{GS, '(', 'k', 3, 0, 48, 65, 0},
		},
		{
			name: "SetPDF417Rows",
			got:  SetPDF417Rows(10),
			want: []byte{GS, '(', 'k', 3, 0, 48, 66, 10},
		},
		{
			name: "SetPDF417ModuleWidth",
			got:  SetPDF417ModuleWidth(3),
			want: []byte{GS, '(', 'k', 3, 0, 48, 67, 3},
		},
		{
			name: "SetPDF417RowHeight",
			got:  SetPDF417RowHeight(4),
			want: []byte{GS, '(', 'k', 3, 0, 48, 68, 4},
		},
		{
			name: "SetPDF417ErrorCorrection",
			got:  SetPDF417ErrorCorrection(2),
			want: []byte{GS, '(', 'k', 3, 0, 48, 69, 2},
		},
		{
			name: "SetPDF417Options",
			got:  SetPDF417Options(1),
			want: []byte{GS, '(', 'k', 3, 0, 48, 70, 1},
		},
		{
			name: "StorePDF417Data",
			got:  StorePDF417Data([]byte("PDF")),
			want: []byte{GS, '(', 'k', 6, 0, 48, 80, 48, 'P', 'D', 'F'},
		},
		{
			name: "PrintPDF417",
			got:  PrintPDF417(),
			want: []byte{GS, '(', 'k', 3, 0, 48, 81, 48},
		},
		{
			name: "BuildPDF417",
			got:  BuildPDF417([]byte("X")),
			want: []byte{GS, '(', 'k', 4, 0, 48, 80, 48, 'X', GS, '(', 'k', 3, 0, 48, 81, 48},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !bytes.Equal(tt.got.Bytes(), tt.want) {
				t.Fatalf("%s = %v, want %v", tt.name, tt.got.Bytes(), tt.want)
			}
			assertGSParenKPacketLengths(t, tt.got.Bytes())
		})
	}
}

func TestPDF417SetupAndDataFlow(t *testing.T) {
	got := append(Cmd{}, SetPDF417Columns(5)...)
	got = append(got, SetPDF417Rows(12)...)
	got = append(got, SetPDF417ModuleWidth(2)...)
	got = append(got, SetPDF417RowHeight(3)...)
	got = append(got, SetPDF417ErrorCorrection(4)...)
	got = append(got, StorePDF417Data([]byte("DATA"))...)
	got = append(got, PrintPDF417()...)

	want := []byte{
		GS, '(', 'k', 3, 0, 48, 65, 5,
		GS, '(', 'k', 3, 0, 48, 66, 12,
		GS, '(', 'k', 3, 0, 48, 67, 2,
		GS, '(', 'k', 3, 0, 48, 68, 3,
		GS, '(', 'k', 3, 0, 48, 69, 4,
		GS, '(', 'k', 7, 0, 48, 80, 48, 'D', 'A', 'T', 'A',
		GS, '(', 'k', 3, 0, 48, 81, 48,
	}

	if !bytes.Equal(got, want) {
		t.Fatalf("PDF417 flow = %v, want %v", got, want)
	}

	assertGSParenKPacketLengths(t, got)
}

func assertGSParenKPacketLengths(t *testing.T, packet []byte) {
	t.Helper()

	for i := 0; i < len(packet); {
		if i+5 > len(packet) {
			t.Fatalf("truncated header at offset %d", i)
		}

		if packet[i] != GS || packet[i+1] != '(' || packet[i+2] != 'k' {
			t.Fatalf("invalid GS ( k header at offset %d: %v", i, packet[i:i+3])
		}

		paramLen := int(packet[i+3]) | (int(packet[i+4]) << 8)
		totalLen := 5 + paramLen
		if i+totalLen > len(packet) {
			t.Fatalf("invalid pL/pH at offset %d: totalLen=%d packet=%d", i, totalLen, len(packet)-i)
		}

		i += totalLen
	}
}
