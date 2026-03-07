//go:build libusb && !cgo

package tmt88v

import "errors"

func openUSBContext() (usbContext, error) {
	return nil, errors.New("usb transport requires cgo: rebuild with CGO_ENABLED=1 and -tags libusb")
}
