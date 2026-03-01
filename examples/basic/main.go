package main

import (
	"log"
	"os"

	"github.com/AkatukiSora/tm-t88v"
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

	// Initialize the printer and print simple text lines.
	if err := p.Init(); err != nil {
		log.Fatalf("initialize printer: %v", err)
	}
	if err := p.PrintText("Hello from tm-t88v basic example\n"); err != nil {
		log.Fatalf("print text: %v", err)
	}
	if err := p.PrintText("This sample demonstrates basic text output.\n"); err != nil {
		log.Fatalf("print text: %v", err)
	}

	// Feed and cut so the output is easy to tear off.
	if err := p.Feed(2); err != nil {
		log.Fatalf("feed paper: %v", err)
	}
	if err := p.Cut(); err != nil {
		log.Fatalf("cut paper: %v", err)
	}

	// Flush buffered commands to the printer device.
	if err := p.Flush(); err != nil {
		log.Fatalf("flush printer: %v", err)
	}
}
