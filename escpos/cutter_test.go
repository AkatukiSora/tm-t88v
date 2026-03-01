package escpos

import (
	"bytes"
	"testing"
)

func TestCutterCommands(t *testing.T) {
	tests := []struct {
		name string
		got  Cmd
		want []byte
	}{
		{
			name: "CutFull",
			got:  Cut(CutFull),
			want: []byte{GS, 'V', 0},
		},
		{
			name: "CutPartial",
			got:  Cut(CutPartial),
			want: []byte{GS, 'V', 1},
		},
		{
			name: "CutFeedFullMode",
			got:  Cut(CutFeedFull),
			want: []byte{GS, 'V', 65},
		},
		{
			name: "CutFeedPartialMode",
			got:  Cut(CutFeedPartial),
			want: []byte{GS, 'V', 66},
		},
		{
			name: "CutWithFeedFull",
			got:  CutWithFeed(CutFeedFull, 3),
			want: []byte{GS, 'V', 65, 3},
		},
		{
			name: "CutWithFeedPartial",
			got:  CutWithFeed(CutFeedPartial, 7),
			want: []byte{GS, 'V', 66, 7},
		},
		{
			name: "CutAndFeedAlias",
			got:  CutAndFeed(CutFeedFull, 5),
			want: []byte{GS, 'V', 65, 5},
		},
		{
			name: "FullCut",
			got:  FullCut(),
			want: []byte{GS, 'V', 0},
		},
		{
			name: "PartialCut",
			got:  PartialCut(),
			want: []byte{GS, 'V', 1},
		},
		{
			name: "FeedAndFullCut",
			got:  FeedAndFullCut(2),
			want: []byte{GS, 'V', 65, 2},
		},
		{
			name: "FeedAndPartialCut",
			got:  FeedAndPartialCut(4),
			want: []byte{GS, 'V', 66, 4},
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

func TestCutterValidation(t *testing.T) {
	tests := []struct {
		name string
		got  Cmd
		want []byte
	}{
		{
			name: "CutInvalidModeDefaultsFull",
			got:  Cut(CutMode(255)),
			want: []byte{GS, 'V', 0},
		},
		{
			name: "CutWithFeedInvalidModeDefaultsFeedFull",
			got:  CutWithFeed(CutMode(255), 6),
			want: []byte{GS, 'V', 65, 6},
		},
		{
			name: "CutWithFeedPartialModeForcesFeedPartial",
			got:  CutWithFeed(CutPartial, 9),
			want: []byte{GS, 'V', 66, 9},
		},
		{
			name: "CutWithFeedClampNegative",
			got:  CutWithFeed(CutFeedFull, -1),
			want: []byte{GS, 'V', 65, 0},
		},
		{
			name: "CutWithFeedClampOverflow",
			got:  CutWithFeed(CutFeedPartial, 999),
			want: []byte{GS, 'V', 66, 255},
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
