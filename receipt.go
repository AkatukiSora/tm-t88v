package tmt88v

import (
	"errors"
	"image"
	"strings"
	"unicode/utf8"

	"github.com/AkatukiSora/tm-t88v/escpos"
	"github.com/AkatukiSora/tm-t88v/imaging"
)

const receiptLineWidth = 32

type ReceiptBuilder struct {
	printer *Printer
	err     error
}

func (p *Printer) Receipt() *ReceiptBuilder {
	return &ReceiptBuilder{printer: p}
}

func (rb *ReceiptBuilder) Header(text string) *ReceiptBuilder {
	return rb.apply(func(p *Printer) error {
		if err := p.SetAlignment(escpos.AlignCenter); err != nil {
			return err
		}
		if err := p.SetBold(true); err != nil {
			return err
		}
		if err := p.PrintText(text + "\n"); err != nil {
			return err
		}
		if err := p.SetBold(false); err != nil {
			return err
		}

		return p.SetAlignment(escpos.AlignLeft)
	})
}

func (rb *ReceiptBuilder) Text(text string) *ReceiptBuilder {
	return rb.apply(func(p *Printer) error {
		return p.PrintText(text + "\n")
	})
}

func (rb *ReceiptBuilder) Bold(text string) *ReceiptBuilder {
	return rb.apply(func(p *Printer) error {
		if err := p.SetBold(true); err != nil {
			return err
		}
		if err := p.PrintText(text + "\n"); err != nil {
			return err
		}

		return p.SetBold(false)
	})
}

func (rb *ReceiptBuilder) Center(text string) *ReceiptBuilder {
	return rb.apply(func(p *Printer) error {
		if err := p.SetAlignment(escpos.AlignCenter); err != nil {
			return err
		}
		if err := p.PrintText(text + "\n"); err != nil {
			return err
		}

		return p.SetAlignment(escpos.AlignLeft)
	})
}

func (rb *ReceiptBuilder) Separator(char string) *ReceiptBuilder {
	separator := "-"
	if r, _ := utf8.DecodeRuneInString(char); r != utf8.RuneError {
		separator = string(r)
	}

	return rb.Text(strings.Repeat(separator, receiptLineWidth))
}

func (rb *ReceiptBuilder) LineItem(name string, price string) *ReceiptBuilder {
	line := formatLineItem(name, price, receiptLineWidth)
	return rb.Text(line)
}

func (rb *ReceiptBuilder) Barcode(system escpos.BarcodeSystem, data string) *ReceiptBuilder {
	return rb.apply(func(p *Printer) error {
		return p.PrintBarcode(system, []byte(data))
	})
}

func (rb *ReceiptBuilder) QRCode(data string) *ReceiptBuilder {
	return rb.apply(func(p *Printer) error {
		return p.PrintQRCode([]byte(data))
	})
}

func (rb *ReceiptBuilder) Image(img image.Image) *ReceiptBuilder {
	return rb.apply(func(p *Printer) error {
		raster, err := imaging.ToRaster(img, imaging.ConvertOptions{})
		if err != nil {
			return err
		}

		return p.PrintImageFromRaster(raster, escpos.ImageModeNormal)
	})
}

func (rb *ReceiptBuilder) Feed(lines int) *ReceiptBuilder {
	return rb.apply(func(p *Printer) error {
		return p.Feed(lines)
	})
}

func (rb *ReceiptBuilder) Cut() *ReceiptBuilder {
	return rb.apply(func(p *Printer) error {
		return p.Cut()
	})
}

func (rb *ReceiptBuilder) Print() error {
	if rb == nil {
		return errors.New("receipt builder is nil")
	}

	rb.addErr(rb.printer.Flush())

	return rb.err
}

func (rb *ReceiptBuilder) apply(fn func(*Printer) error) *ReceiptBuilder {
	if rb == nil {
		return nil
	}
	if rb.err != nil {
		return rb
	}

	rb.addErr(fn(rb.printer))

	return rb
}

func (rb *ReceiptBuilder) addErr(err error) {
	if rb == nil || err == nil {
		return
	}
	if rb.err == nil {
		rb.err = err
		return
	}

	rb.err = errors.Join(rb.err, err)
}

func formatLineItem(name string, price string, width int) string {
	if width <= 0 {
		return name + price
	}

	nameRunes := []rune(name)
	priceRunes := []rune(price)

	if len(priceRunes) >= width {
		return string(priceRunes[len(priceRunes)-width:])
	}

	if len(nameRunes)+len(priceRunes) <= width {
		spacing := width - len(nameRunes) - len(priceRunes)
		return string(nameRunes) + strings.Repeat(" ", spacing) + string(priceRunes)
	}

	maxNameWidth := width - len(priceRunes) - 1
	if maxNameWidth < 0 {
		maxNameWidth = 0
	}
	if len(nameRunes) > maxNameWidth {
		nameRunes = nameRunes[:maxNameWidth]
	}

	spacing := width - len(nameRunes) - len(priceRunes)
	if spacing < 1 {
		spacing = 1
	}

	return string(nameRunes) + strings.Repeat(" ", spacing) + string(priceRunes)
}
