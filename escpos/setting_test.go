package escpos

import (
	"bytes"
	"testing"
)

func TestSettingEnvelopeBuilders(t *testing.T) {
	largePayload := bytes.Repeat([]byte{0xCC}, 513)

	tests := []struct {
		name    string
		family  byte
		payload []byte
		got     Cmd
	}{
		{
			name:    "GSParenE",
			family:  'E',
			payload: []byte{0x01, 0x02},
			got:     GSParenE(0x01, 0x02),
		},
		{
			name:    "GSParenMWithLargePayload",
			family:  'M',
			payload: largePayload,
			got:     GSParenM(largePayload...),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertGSParenSettingPacket(t, tt.got.Bytes(), tt.family, tt.payload)
		})
	}
}

func TestSettingCommands(t *testing.T) {
	tests := []struct {
		name string
		got  Cmd
		want []byte
	}{
		{
			name: "UserSettingCommand",
			got: UserSettingCommand(UserSettingOp{
				Function: 0x11,
				Mode:     0x22,
				Payload:  []byte{0x33},
			}),
			want: []byte{GS, '(', 'E', 3, 0, 0x11, 0x22, 0x33},
		},
		{
			name: "MemorySwitchCommand",
			got: MemorySwitchCommand(UserSettingOp{
				Function: 0x44,
				Mode:     0x55,
				Payload:  []byte{0x66, 0x77},
			}),
			want: []byte{GS, '(', 'M', 4, 0, 0x44, 0x55, 0x66, 0x77},
		},
		{
			name: "UserSettingRead",
			got:  UserSettingRead(0x30, 0x01),
			want: []byte{GS, '(', 'E', 2, 0, 0x30, 0x01},
		},
		{
			name: "UserSettingWrite",
			got:  UserSettingWrite(0x30, 0x01, []byte{0x99, 0x88}),
			want: []byte{GS, '(', 'E', 4, 0, 0x30, 0x01, 0x99, 0x88},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !bytes.Equal(tt.got.Bytes(), tt.want) {
				t.Fatalf("%s = %v, want %v", tt.name, tt.got.Bytes(), tt.want)
			}

			family := tt.want[2]
			payload := tt.want[5:]
			assertGSParenSettingPacket(t, tt.got.Bytes(), family, payload)
		})
	}
}

func assertGSParenSettingPacket(t *testing.T, got []byte, family byte, payload []byte) {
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
