package tmt88v

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/AkatukiSora/tm-t88v/escpos"
)

func TestReceiptFullChain(t *testing.T) {
	transport := &mockPrinterTransport{}
	p, err := New(transport)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	img := image.NewGray(image.Rect(0, 0, 8, 1))
	for x := 0; x < 8; x++ {
		img.SetGray(x, 0, color.Gray{Y: 0})
	}

	err = p.Receipt().
		Header("SHOP").
		Text("item").
		Bold("BOLD").
		Center("CENTER").
		Separator("-").
		LineItem("Tea", "$2.50").
		Barcode(escpos.BarcodeCODE128, "{B12").
		QRCode("PAYLOAD").
		Image(img).
		Feed(2).
		Cut().
		Print()
	if err != nil {
		t.Fatalf("Receipt full chain Print: %v", err)
	}

	want := []byte{}
	want = append(want, escpos.SetAlignment(escpos.AlignCenter).Bytes()...)
	want = append(want, escpos.SetBold(true).Bytes()...)
	want = append(want, []byte("SHOP\n")...)
	want = append(want, escpos.SetBold(false).Bytes()...)
	want = append(want, escpos.SetAlignment(escpos.AlignLeft).Bytes()...)
	want = append(want, []byte("item\n")...)
	want = append(want, escpos.SetBold(true).Bytes()...)
	want = append(want, []byte("BOLD\n")...)
	want = append(want, escpos.SetBold(false).Bytes()...)
	want = append(want, escpos.SetAlignment(escpos.AlignCenter).Bytes()...)
	want = append(want, []byte("CENTER\n")...)
	want = append(want, escpos.SetAlignment(escpos.AlignLeft).Bytes()...)
	want = append(want, []byte(strings.Repeat("-", receiptLineWidth)+"\n")...)
	want = append(want, []byte(formatLineItem("Tea", "$2.50", receiptLineWidth)+"\n")...)
	want = append(want, escpos.PrintBarcode(escpos.BarcodeCODE128, []byte("{B12")).Bytes()...)
	want = append(want, escpos.BuildQRCode(escpos.QRModel2, 6, escpos.QRECM, []byte("PAYLOAD")).Bytes()...)
	want = append(want, escpos.RasterImage(escpos.ImageModeNormal, 1, 1, []byte{0xFF}).Bytes()...)
	want = append(want, escpos.FeedLines(2).Bytes()...)
	want = append(want, escpos.FeedAndFullCut(6).Bytes()...)

	if got := transport.allWrites(); !bytes.Equal(got, want) {
		t.Fatalf("full chain writes mismatch: got %v, want %v", got, want)
	}
	if transport.flushCount != 1 {
		t.Fatalf("full chain flush count = %d, want 1", transport.flushCount)
	}
}

func TestReceiptChainFormattingHelpers(t *testing.T) {
	tests := []struct {
		name  string
		build func(*ReceiptBuilder) *ReceiptBuilder
		want  []byte
	}{
		{
			name: "Header",
			build: func(rb *ReceiptBuilder) *ReceiptBuilder {
				return rb.Header("SHOP")
			},
			want: append(
				append(
					append(
						append(
							escpos.SetAlignment(escpos.AlignCenter).Bytes(),
							escpos.SetBold(true).Bytes()...,
						),
						[]byte("SHOP\n")...,
					),
					escpos.SetBold(false).Bytes()...,
				),
				escpos.SetAlignment(escpos.AlignLeft).Bytes()...,
			),
		},
		{
			name: "Text",
			build: func(rb *ReceiptBuilder) *ReceiptBuilder {
				return rb.Text("item")
			},
			want: []byte("item\n"),
		},
		{
			name: "Bold",
			build: func(rb *ReceiptBuilder) *ReceiptBuilder {
				return rb.Bold("hot")
			},
			want: append(
				append(
					escpos.SetBold(true).Bytes(),
					[]byte("hot\n")...,
				),
				escpos.SetBold(false).Bytes()...,
			),
		},
		{
			name: "Center",
			build: func(rb *ReceiptBuilder) *ReceiptBuilder {
				return rb.Center("mid")
			},
			want: append(
				append(
					escpos.SetAlignment(escpos.AlignCenter).Bytes(),
					[]byte("mid\n")...,
				),
				escpos.SetAlignment(escpos.AlignLeft).Bytes()...,
			),
		},
		{
			name: "Separator",
			build: func(rb *ReceiptBuilder) *ReceiptBuilder {
				return rb.Separator("=")
			},
			want: []byte(strings.Repeat("=", receiptLineWidth) + "\n"),
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			transport := &mockPrinterTransport{}
			p, err := New(transport)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			rb := p.Receipt()
			if got := tc.build(rb); got != rb {
				t.Fatalf("%s should keep chain fluent", tc.name)
			}

			if err := rb.Print(); err != nil {
				t.Fatalf("%s Print: %v", tc.name, err)
			}

			if got := transport.allWrites(); !bytes.Equal(got, tc.want) {
				t.Fatalf("%s writes mismatch: got %v, want %v", tc.name, got, tc.want)
			}
			if transport.flushCount != 1 {
				t.Fatalf("%s flush count = %d, want 1", tc.name, transport.flushCount)
			}
		})
	}
}

func TestReceiptLineItemLayout(t *testing.T) {
	tests := []struct {
		name  string
		item  string
		price string
		want  string
	}{
		{
			name:  "fit in one line",
			item:  "Coffee",
			price: "$12.00",
			want:  "Coffee                    $12.00",
		},
		{
			name:  "truncate long item",
			item:  "Extra Long Product Name That Exceeds Width",
			price: "$1.00",
			want:  "Extra Long Product Name Th $1.00",
		},
		{
			name:  "price wider than line",
			item:  "ignored",
			price: "1234567890123456789012345678901234",
			want:  "34567890123456789012345678901234",
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := formatLineItem(tc.item, tc.price, receiptLineWidth)
			if got != tc.want {
				t.Fatalf("formatLineItem() = %q, want %q", got, tc.want)
			}

			if len([]rune(got)) != receiptLineWidth {
				t.Fatalf("line width = %d, want %d", len([]rune(got)), receiptLineWidth)
			}
		})
	}

	transport := &mockPrinterTransport{}
	p, err := New(transport)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if err := p.Receipt().LineItem("Coffee", "$12.00").Print(); err != nil {
		t.Fatalf("LineItem Print: %v", err)
	}

	if got, want := transport.allWrites(), []byte("Coffee                    $12.00\n"); !bytes.Equal(got, want) {
		t.Fatalf("LineItem writes mismatch: got %q, want %q", got, want)
	}
}

func TestReceiptErrorPropagation(t *testing.T) {
	errWrite := errors.New("write failed")
	errFlush := errors.New("flush failed")

	tests := []struct {
		name       string
		transport  *mockPrinterTransport
		action     func(*ReceiptBuilder)
		wantErrors []error
		wantFlush  int
		wantWrites int
	}{
		{
			name: "printer write error is retained",
			transport: &mockPrinterTransport{
				writeErr: errWrite,
			},
			action: func(rb *ReceiptBuilder) {
				rb.Text("item").Cut()
			},
			wantErrors: []error{errWrite},
			wantFlush:  1,
			wantWrites: 0,
		},
		{
			name: "printer flush error is retained",
			transport: &mockPrinterTransport{
				flushErr: errFlush,
			},
			action: func(rb *ReceiptBuilder) {
				rb.Text("item")
			},
			wantErrors: []error{errFlush},
			wantFlush:  1,
			wantWrites: 1,
		},
		{
			name: "write and flush errors are accumulated",
			transport: &mockPrinterTransport{
				writeErr: errWrite,
				flushErr: errFlush,
			},
			action: func(rb *ReceiptBuilder) {
				rb.Text("item")
			},
			wantErrors: []error{errWrite, errFlush},
			wantFlush:  1,
			wantWrites: 0,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			p, err := New(tc.transport)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			rb := p.Receipt()
			tc.action(rb)
			err = rb.Print()
			if err == nil {
				t.Fatalf("expected error")
			}
			for _, expected := range tc.wantErrors {
				if !errors.Is(err, expected) {
					t.Fatalf("error %v does not contain %v", err, expected)
				}
			}
			if tc.transport.flushCount != tc.wantFlush {
				t.Fatalf("flush count = %d, want %d", tc.transport.flushCount, tc.wantFlush)
			}
			if got := len(tc.transport.writeChunks); got != tc.wantWrites {
				t.Fatalf("write call count = %d, want %d", got, tc.wantWrites)
			}
		})
	}
}
