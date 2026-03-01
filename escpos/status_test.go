package escpos

import (
	"bytes"
	"testing"
)

func TestStatusCommandBytes(t *testing.T) {
	tests := []struct {
		name string
		cmd  Cmd
		want []byte
	}{
		{
			name: "RealtimeStatus",
			cmd:  RealtimeStatus(0x01),
			want: []byte{DLE, EOT, 0x01},
		},
		{
			name: "EnableASB",
			cmd:  EnableASB(0xFF),
			want: []byte{GS, 'a', 0xFF},
		},
		{
			name: "PrinterID",
			cmd:  PrinterID(0x01),
			want: []byte{GS, 'I', 0x01},
		},
		{
			name: "RequestStatus",
			cmd:  RequestStatus(0x04),
			want: []byte{GS, 'r', 0x04},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !bytes.Equal(tt.cmd.Bytes(), tt.want) {
				t.Errorf("%s = %v, want %v", tt.name, tt.cmd.Bytes(), tt.want)
			}
		})
	}
}
