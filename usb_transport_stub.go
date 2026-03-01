//go:build !libusb

package tmt88v

import "errors"

func openUSBContext() (usbContext, error) {
	return nil, errors.New("usb transport requires -tags libusb with system libusb-1.0")
}
