package escpos

import (
	"bytes"
	"testing"
)

func TestPageCommands(t *testing.T) {
	tests := []struct {
		name string
		got  Cmd
		want []byte
	}{
		{
			name: "EnterPageMode",
			got:  EnterPageMode(),
			want: []byte{ESC, 'L'},
		},
		{
			name: "ExitPageMode",
			got:  ExitPageMode(),
			want: []byte{ESC, 'S'},
		},
		{
			name: "SetPrintDirectionTopToBottom",
			got:  SetPrintDirection(PrintDirectionTopToBottom),
			want: []byte{ESC, 'T', 3},
		},
		{
			name: "SetPrintArea",
			got:  SetPrintArea(10, 20, 300, 400),
			want: []byte{ESC, 'W', 10, 0, 20, 0, 44, 1, 144, 1},
		},
		{
			name: "PrintAndFeed",
			got:  PrintAndFeed(),
			want: []byte{FF},
		},
		{
			name: "CancelPageData",
			got:  CancelPageData(),
			want: []byte{ESC, FF},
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

func TestPageValidation(t *testing.T) {
	tests := []struct {
		name string
		got  Cmd
		want []byte
	}{
		{
			name: "SetPrintDirectionInvalidDefaultsLeftToRight",
			got:  SetPrintDirection(PrintDirection(255)),
			want: []byte{ESC, 'T', 0},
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
