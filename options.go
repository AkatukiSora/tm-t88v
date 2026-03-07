package tmt88v

import (
	"os"
	"strings"
	"time"
)

const defaultBufferSize = 4096

const defaultTextEncoding = "shift_jis"

const (
	defaultUSBVID             = 0x04b8
	defaultUSBPID             = 0x0202
	defaultUSBConfigNumber    = 1
	defaultUSBInterface       = 0
	defaultUSBAltSetting      = 0
	defaultUSBOutEndpoint     = 0x01
	defaultUSBInEndpoint      = 0x82
	defaultUSBTransferTimeout = 5 * time.Second
	defaultPaperWidth         = 576
)

// config holds configuration for the printer connection.
type config struct {
	bufferSize         int
	fileOpenFlags      int
	fileSyscallWrite   int
	textEncoding       string
	paperWidth         int
	dithering          bool
	usbVID             uint16
	usbPID             uint16
	usbConfigNumber    int
	usbInterfaceNumber int
	usbAltSetting      int
	usbOutEndpoint     uint8
	usbInEndpoint      uint8
	usbSerial          string
	usbTransferTimeout time.Duration
}

func defaultConfig() *config {
	return &config{
		bufferSize:         defaultBufferSize,
		fileOpenFlags:      0,
		fileSyscallWrite:   -1,
		textEncoding:       defaultTextEncoding,
		paperWidth:         defaultPaperWidth,
		usbVID:             defaultUSBVID,
		usbPID:             defaultUSBPID,
		usbConfigNumber:    defaultUSBConfigNumber,
		usbInterfaceNumber: defaultUSBInterface,
		usbAltSetting:      defaultUSBAltSetting,
		usbOutEndpoint:     defaultUSBOutEndpoint,
		usbInEndpoint:      defaultUSBInEndpoint,
		usbTransferTimeout: defaultUSBTransferTimeout,
	}
}

func WithTextEncoding(name string) Option {
	return func(c *config) {
		if v := strings.TrimSpace(name); v != "" {
			c.textEncoding = v
		}
	}
}

// Option is a functional option for configuring the printer or transport.
type Option func(*config)

// WithBufferSize sets the write buffer size for FileTransport.
func WithBufferSize(n int) Option {
	return func(c *config) {
		if n > 0 {
			c.bufferSize = n
		}
	}
}

// WithFileOpenMode sets os.OpenFile flags used by FileTransport.
// Use os.O_WRONLY for write-only devices like /dev/usb/lp0.
func WithFileOpenMode(flags int) Option {
	return func(c *config) {
		if flags&(os.O_WRONLY|os.O_RDWR) == 0 {
			return
		}
		c.fileOpenFlags = flags
	}
}

// WithFileWriteOnly is a shorthand for WithFileOpenMode(os.O_WRONLY).
func WithFileWriteOnly() Option {
	return WithFileOpenMode(os.O_WRONLY)
}

// WithFileSyscallWrite forces FileTransport to use syscall.Write.
func WithFileSyscallWrite() Option {
	return func(c *config) {
		c.fileSyscallWrite = 1
	}
}

// WithFileNoSyscallWrite disables syscall.Write in FileTransport.
func WithFileNoSyscallWrite() Option {
	return func(c *config) {
		c.fileSyscallWrite = 0
	}
}

// WithVIDPID sets USB vendor/product IDs used by USBTransport.
func WithVIDPID(vid, pid uint16) Option {
	return func(c *config) {
		if vid != 0 {
			c.usbVID = vid
		}
		if pid != 0 {
			c.usbPID = pid
		}
	}
}

// WithSerial selects a USB device serial number.
func WithSerial(serial string) Option {
	return func(c *config) {
		c.usbSerial = serial
	}
}

// WithUSBConfig sets the USB configuration number.
func WithUSBConfig(number int) Option {
	return func(c *config) {
		if number > 0 {
			c.usbConfigNumber = number
		}
	}
}

// WithUSBInterface sets the USB interface and alt-setting numbers.
func WithUSBInterface(number, altSetting int) Option {
	return func(c *config) {
		if number >= 0 {
			c.usbInterfaceNumber = number
		}
		if altSetting >= 0 {
			c.usbAltSetting = altSetting
		}
	}
}

// WithUSBEndpoints sets USB endpoint addresses used by USBTransport.
func WithUSBEndpoints(outAddress, inAddress uint8) Option {
	return func(c *config) {
		if outAddress != 0 {
			c.usbOutEndpoint = outAddress
		}
		if inAddress != 0 {
			c.usbInEndpoint = inAddress
		}
	}
}

// WithUSBTransferTimeout sets read/write transfer timeout for USBTransport.
func WithUSBTransferTimeout(timeout time.Duration) Option {
	return func(c *config) {
		if timeout >= 0 {
			c.usbTransferTimeout = timeout
		}
	}
}

// WithPaperWidth sets the maximum paper width in dots used when converting
// image.Image to raster data via PrintImage. Default is 576 (80mm at 203 dpi).
func WithPaperWidth(dots int) Option {
	return func(c *config) {
		if dots > 0 {
			c.paperWidth = dots
		}
	}
}

// WithDithering controls whether Floyd-Steinberg dithering is used when
// converting image.Image to raster data via PrintImage. Default is false
// (threshold-based conversion).
func WithDithering(enabled bool) Option {
	return func(c *config) {
		c.dithering = enabled
	}
}
