package escpos

import (
	"bytes"
	"testing"
)

func TestNVEnvelopeBuilders(t *testing.T) {
	longPayload := bytes.Repeat([]byte{0xA5}, 300)

	tests := []struct {
		name    string
		family  byte
		payload []byte
		got     Cmd
	}{
		{
			name:    "GSParenC",
			family:  'C',
			payload: []byte{0x10, 0x20, 0x30},
			got:     GSParenC(0x10, 0x20, 0x30),
		},
		{
			name:    "GSParenLWithLargePayload",
			family:  'L',
			payload: longPayload,
			got:     GSParenL(longPayload...),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertGSParenFamilyPacket(t, tt.got.Bytes(), tt.family, tt.payload)
		})
	}
}

func TestNVCommands(t *testing.T) {
	longData := bytes.Repeat([]byte{0x7F}, 260)

	tests := []struct {
		name string
		got  Cmd
		want []byte
	}{
		{
			name: "NVUserMemoryCommand",
			got: NVUserMemoryCommand(NVUserMemoryOp{
				Function: 0x31,
				Mode:     0x01,
				Payload:  []byte{0xAA, 0xBB},
			}),
			want: []byte{GS, '(', 'C', 4, 0, 0x31, 0x01, 0xAA, 0xBB},
		},
		{
			name: "NVGraphicsCommand",
			got: NVGraphicsCommand(NVGraphicsOp{
				Function: 0x45,
				Mode:     0x30,
				KeyCode:  0x1234,
				Payload:  []byte{0xDE, 0xAD},
			}),
			want: []byte{GS, '(', 'L', 6, 0, 0x45, 0x30, 0x34, 0x12, 0xDE, 0xAD},
		},
		{
			name: "NVGraphicsByKey",
			got:  NVGraphicsByKey(0x40, 0x02, 0x0102, longData),
			want: append([]byte{GS, '(', 'L', 8, 1, 0x40, 0x02, 0x02, 0x01}, longData...),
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

func assertGSParenFamilyPacket(t *testing.T, got []byte, family byte, payload []byte) {
	t.Helper()

	if len(got) != len(payload)+5 {
		t.Fatalf("length = %d, want %d", len(got), len(payload)+5)
	}

	if got[0] != GS || got[1] != '(' || got[2] != family {
		t.Fatalf("header = %v, want [%d %d %d]", got[:3], GS, '(', family)
	}

	pL := int(got[3])
	pH := int(got[4])
	paramLen := pL | (pH << 8)
	if paramLen != len(payload) {
		t.Fatalf("pL/pH length = %d, want %d", paramLen, len(payload))
	}

	if !bytes.Equal(got[5:], payload) {
		t.Fatalf("payload = %v, want %v", got[5:], payload)
	}
}
