// Package tmt88v provides a comprehensive Go library for the Epson TM-T88V (M244A)
// thermal receipt printer. It supports all ESC/POS commands supported by the TM-T88V,
// with both a low-level command builder API and a high-level receipt builder API.
//
// # Connection
//
// Connect to the printer via USB (/dev/usb/lp0) using FileTransport,
// or via direct USB bulk transfer using USBTransport (requires libusb-1.0).
//
// # Usage
//
//	p, err := tmt88v.Open("/dev/usb/lp0")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer p.Close()
//
//	p.Receipt().
//	    Header("My Shop").
//	    Text("Item 1").
//	    Cut().
//	    Print()
package tmt88v
