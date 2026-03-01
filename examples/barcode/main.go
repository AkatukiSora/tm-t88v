package main

import (
	"log"
	"os"

	"github.com/AkatukiSora/tm-t88v"
	"github.com/AkatukiSora/tm-t88v/escpos"
)

const defaultDevicePath = "/dev/usb/lp0"

func main() {
	// Resolve the printer device path from the first argument.
	devicePath := defaultDevicePath
	if len(os.Args) > 1 {
		devicePath = os.Args[1]
	}

	// Open and close the printer connection.
	p, err := tmt88v.Open(devicePath)
	if err != nil {
		log.Fatalf("open printer %q: %v", devicePath, err)
	}
	defer func() {
		if closeErr := p.Close(); closeErr != nil {
			log.Printf("close printer: %v", closeErr)
		}
	}()

	// Initialize the printer and print label text.
	if err := p.Init(); err != nil {
		log.Fatalf("initialize printer: %v", err)
	}
	if err := p.PrintText("Barcode and QR example\n"); err != nil {
		log.Fatalf("print heading: %v", err)
	}

	// Print one CODE128 barcode and one QR code.
	if err := p.PrintBarcode(escpos.BarcodeCODE128, []byte("{B123456789")); err != nil {
		log.Fatalf("print barcode: %v", err)
	}
	if err := p.Feed(1); err != nil {
		log.Fatalf("feed paper: %v", err)
	}
	if err := p.PrintQRCode([]byte("https://github.com/AkatukiSora/tm-t88v")); err != nil {
		log.Fatalf("print QR code: %v", err)
	}

	// Feed, cut, and flush to complete the sample output.
	if err := p.Feed(2); err != nil {
		log.Fatalf("feed paper: %v", err)
	}
	if err := p.Cut(); err != nil {
		log.Fatalf("cut paper: %v", err)
	}
	if err := p.Flush(); err != nil {
		log.Fatalf("flush printer: %v", err)
	}
}
