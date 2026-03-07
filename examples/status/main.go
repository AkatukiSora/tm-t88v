package main

import (
	"fmt"
	"log"
	"os"
	"strings"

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

	// Query and print the current status bits from the printer.
	if strings.HasPrefix(devicePath, "/dev/usb/lp") {
		fmt.Fprintln(os.Stderr, "WARNING: status polling requires bidirectional USB communication.")
		fmt.Fprintln(os.Stderr, "The usblp driver (/dev/usb/lp*) does not support reading responses.")
		fmt.Fprintln(os.Stderr, "Build with -tags libusb and use the USB transport for status queries.")
	}

	status, err := p.Status()
	if err != nil {
		log.Fatalf("read printer status: %v", err)
	}

	fmt.Printf("Online: %t\n", status.Online)
	fmt.Printf("Drawer Open: %t\n", status.DrawerOpen)
	fmt.Printf("Cover Open: %t\n", status.CoverOpen)
	fmt.Printf("Paper Feed Button: %t\n", status.PaperFeedButton)
	fmt.Printf("Waiting For Online: %t\n", status.WaitingForOnline)
	fmt.Printf("Recoverable Error: %t\n", status.RecoverableError)
	fmt.Printf("Autocutter Error: %t\n", status.AutocutterError)
	fmt.Printf("Unrecoverable Error: %t\n", status.UnrecoverableError)
	fmt.Printf("Auto Recoverable Error: %t\n", status.AutoRecoverableError)
	fmt.Printf("Paper Near End: %t\n", status.PaperNearEnd)
	fmt.Printf("Paper End: %t\n", status.PaperEnd)
}
