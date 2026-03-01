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

	// Initialize the printer before building the receipt.
	if err := p.Init(); err != nil {
		log.Fatalf("initialize printer: %v", err)
	}

	// Use the high-level ReceiptBuilder to format a small receipt.
	if err := p.Receipt().
		Header("Coffee Stand").
		Text("Order #42").
		Separator("-").
		LineItem("Drip Coffee", "$3.00").
		LineItem("Blueberry Muffin", "$2.50").
		Separator("-").
		Bold("TOTAL                  $5.50").
		Center("Thank you!").
		Feed(2).
		Cut().
		Print(); err != nil {
		log.Fatalf("print receipt: %v", err)
	}
}
