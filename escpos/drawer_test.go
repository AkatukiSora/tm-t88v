package escpos

import (
	"bytes"
	"testing"
)

func TestDrawerCommands(t *testing.T) {
	tests := []struct {
		name string
		got  Cmd
		want []byte
	}{
		{
			name: "PulseDrawerPin2",
			got:  PulseDrawer(DrawerPin2, 48, 120),
			want: []byte{ESC, 'p', 0, 48, 120},
		},
		{
			name: "PulseDrawerPin5",
			got:  PulseDrawer(DrawerPin5, 30, 30),
			want: []byte{ESC, 'p', 1, 30, 30},
		},
		{
			name: "KickDrawerAlias",
			got:  KickDrawer(DrawerPin2, 40, 60),
			want: []byte{ESC, 'p', 0, 40, 60},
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

func TestDrawerValidation(t *testing.T) {
	tests := []struct {
		name string
		got  Cmd
		want []byte
	}{
		{
			name: "InvalidPinDefaultsToPin2",
			got:  PulseDrawer(DrawerPin(9), 48, 48),
			want: []byte{ESC, 'p', 0, 48, 48},
		},
		{
			name: "ClampNegativePulseValues",
			got:  PulseDrawer(DrawerPin2, -1, -10),
			want: []byte{ESC, 'p', 0, 0, 0},
		},
		{
			name: "ClampOverflowPulseValues",
			got:  PulseDrawer(DrawerPin5, 300, 999),
			want: []byte{ESC, 'p', 1, 255, 255},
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

func TestRealtimeDrawerKick(t *testing.T) {
	tests := []struct {
		name string
		got  Cmd
		want []byte
	}{
		{
			name: "RealtimeKickPin2",
			got:  RealtimeDrawerKick(DrawerPin2),
			want: []byte{DLE, DC4, 0x01, 0x00, 0x00},
		},
		{
			name: "RealtimeKickPin5",
			got:  RealtimeDrawerKick(DrawerPin5),
			want: []byte{DLE, DC4, 0x01, 0x00, 0x01},
		},
		{
			name: "RealtimeKickInvalidPinDefaultsToPin2",
			got:  RealtimeDrawerKick(DrawerPin(9)),
			want: []byte{DLE, DC4, 0x01, 0x00, 0x00},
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
