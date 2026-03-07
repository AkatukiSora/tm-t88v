package main

import (
	"log"
	"os"
	"strings"

	"github.com/AkatukiSora/tm-t88v"
)

const defaultDevicePath = "/dev/usb/lp0"

func main() {
	args := os.Args[1:]
	tag := "TEST"
	for len(args) > 0 {
		switch {
		case strings.EqualFold(args[0], "-tag"):
			if len(args) < 2 {
				log.Fatal("-tag requires a value")
			}
			tag = args[1]
			args = args[2:]
		default:
			goto argsDone
		}
	}
argsDone:

	// Resolve the printer device path from the first argument.
	devicePath := defaultDevicePath
	if len(args) > 0 {
		devicePath = args[0]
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
	if tag != "" {
		if err := p.PrintText("[" + tag + "]\n"); err != nil {
			log.Fatalf("print tag: %v", err)
		}
	}
	if err := p.PrintText("Hello from tm-t88v basic example\n"); err != nil {
		log.Fatalf("print text: %v", err)
	}
	if err := p.PrintText("This sample demonstrates basic text output.\n"); err != nil {
		log.Fatalf("print text: %v", err)
	}

	if err := p.Cut(); err != nil {
		log.Fatalf("cut: %v", err)
	}
}
