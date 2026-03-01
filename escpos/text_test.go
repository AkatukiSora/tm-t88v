package escpos

import (
	"bytes"
	"testing"
)

func TestTextCommandBytes(t *testing.T) {
	tests := []struct {
		name string
		cmd  Cmd
		want []byte
	}{
		{
			name: "Initialize",
			cmd:  Initialize(),
			want: []byte{ESC, '@'},
		},
		{
			name: "SetPrintMode",
			cmd:  SetPrintMode(0x39),
			want: []byte{ESC, '!', 0x39},
		},
		{
			name: "SetAlignmentCenter",
			cmd:  SetAlignment(AlignCenter),
			want: []byte{ESC, 'a', 0x01},
		},
		{
			name: "SetBoldOn",
			cmd:  SetBold(true),
			want: []byte{ESC, 'E', 0x01},
		},
		{
			name: "SetUnderlineTwoDot",
			cmd:  SetUnderline(UnderlineTwoDot),
			want: []byte{ESC, '-', 0x02},
		},
		{
			name: "SetCharacterSize2x3",
			cmd:  SetCharacterSize(2, 3),
			want: []byte{GS, '!', 0x12},
		},
		{
			name: "SetInverseOn",
			cmd:  SetInverse(true),
			want: []byte{GS, 'B', 0x01},
		},
		{
			name: "SetRotation90On",
			cmd:  SetRotation90(true),
			want: []byte{ESC, 'V', 0x01},
		},
		{
			name: "FeedLines",
			cmd:  FeedLines(3),
			want: []byte{ESC, 'd', 0x03},
		},
		{
			name: "FeedDots",
			cmd:  FeedDots(24),
			want: []byte{ESC, 'J', 0x18},
		},
		{
			name: "SelectCodePage",
			cmd:  SelectCodePage(30),
			want: []byte{ESC, 't', 0x1E},
		},
		{
			name: "SelectInternationalSet",
			cmd:  SelectInternationalSet(4),
			want: []byte{ESC, 'R', 0x04},
		},
		{
			name: "SetLineSpacing",
			cmd:  SetLineSpacing(30),
			want: []byte{ESC, '3', 0x1E},
		},
		{
			name: "ResetLineSpacing",
			cmd:  ResetLineSpacing(),
			want: []byte{ESC, '2'},
		},
		{
			name: "SetTabs",
			cmd:  SetTabs(4, 8, 16),
			want: []byte{ESC, 'D', 0x04, 0x08, 0x10, NUL},
		},
		{
			name: "SetTabsClear",
			cmd:  SetTabs(),
			want: []byte{ESC, 'D', NUL},
		},
		{
			name: "HorizontalTab",
			cmd:  HorizontalTab(),
			want: []byte{HT},
		},
		{
			name: "LineFeed",
			cmd:  LineFeed(),
			want: []byte{LF},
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

func TestTextValidation(t *testing.T) {
	tests := []struct {
		name string
		cmd  Cmd
		want []byte
	}{
		{
			name: "SetAlignmentInvalidDefaultsLeft",
			cmd:  SetAlignment(Alignment(9)),
			want: []byte{ESC, 'a', byte(AlignLeft)},
		},
		{
			name: "SetUnderlineInvalidDefaultsOff",
			cmd:  SetUnderline(Underline(9)),
			want: []byte{ESC, '-', byte(UnderlineOff)},
		},
		{
			name: "SetCharacterSizeClampLowHigh",
			cmd:  SetCharacterSize(0, 9),
			want: []byte{GS, '!', 0x07},
		},
		{
			name: "SetCharacterSizeClampHighLow",
			cmd:  SetCharacterSize(9, 0),
			want: []byte{GS, '!', 0x70},
		},
		{
			name: "FeedLinesClampNegative",
			cmd:  FeedLines(-1),
			want: []byte{ESC, 'd', 0x00},
		},
		{
			name: "FeedLinesClampOverflow",
			cmd:  FeedLines(300),
			want: []byte{ESC, 'd', 0xFF},
		},
		{
			name: "FeedDotsClampNegative",
			cmd:  FeedDots(-1),
			want: []byte{ESC, 'J', 0x00},
		},
		{
			name: "FeedDotsClampOverflow",
			cmd:  FeedDots(999),
			want: []byte{ESC, 'J', 0xFF},
		},
		{
			name: "SelectCodePageClampNegative",
			cmd:  SelectCodePage(-1),
			want: []byte{ESC, 't', 0x00},
		},
		{
			name: "SelectCodePageClampOverflow",
			cmd:  SelectCodePage(999),
			want: []byte{ESC, 't', 0xFF},
		},
		{
			name: "SelectInternationalSetClampNegative",
			cmd:  SelectInternationalSet(-1),
			want: []byte{ESC, 'R', 0x00},
		},
		{
			name: "SelectInternationalSetClampOverflow",
			cmd:  SelectInternationalSet(999),
			want: []byte{ESC, 'R', 0xFF},
		},
		{
			name: "SetLineSpacingClampNegative",
			cmd:  SetLineSpacing(-5),
			want: []byte{ESC, '3', 0x00},
		},
		{
			name: "SetLineSpacingClampOverflow",
			cmd:  SetLineSpacing(999),
			want: []byte{ESC, '3', 0xFF},
		},
		{
			name: "SetTabsFiltersInvalidStops",
			cmd:  SetTabs(8, 8, 4, -1, 12, 300, 16),
			want: []byte{ESC, 'D', 0x08, 0x0C, 0x10, NUL},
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

func TestTextSetTabsLimit(t *testing.T) {
	stops := make([]int, 40)
	for i := range stops {
		stops[i] = i + 1
	}

	cmd := SetTabs(stops...)
	want := make([]byte, 0, 35)
	want = append(want, ESC, 'D')
	for i := 1; i <= 32; i++ {
		want = append(want, byte(i))
	}
	want = append(want, NUL)

	if !bytes.Equal(cmd.Bytes(), want) {
		t.Errorf("SetTabs() = %v, want %v", cmd.Bytes(), want)
	}
}
