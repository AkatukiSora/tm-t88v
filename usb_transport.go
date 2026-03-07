package tmt88v

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"syscall"
	"time"
)

const (
	usbPreflightCodePermissionDenied = "permission_denied"
	usbPreflightCodeDeviceNotFound   = "device_not_found"
	usbPreflightCodeInterfaceBusy    = "interface_busy"
	usbPreflightCodeTimeout          = "timeout"
	usbPreflightCodeUnknown          = "unknown"
)

// USBTransport implements Transport using USB bulk endpoints.
type USBTransport struct {
	ctx             usbContext
	dev             usbDevice
	cfg             usbConfig
	intf            usbInterface
	in              usbInEndpoint
	out             usbOutEndpoint
	transferTimeout time.Duration
}

var _ Transport = (*USBTransport)(nil)

var (
	errUSBTransportRequiresLibusb = errors.New("usb transport requires -tags libusb with system libusb-1.0")
	errUSBTransportRequiresCGO    = errors.New("usb transport requires cgo: rebuild with CGO_ENABLED=1 and -tags libusb")
)

type usbContext interface {
	OpenDeviceWithVIDPID(vid, pid uint16) (usbDevice, error)
	Close() error
}

type usbDevice interface {
	SerialNumber() (string, error)
	Config(cfgNum int) (usbConfig, error)
	Close() error
}

type usbConfig interface {
	Interface(num, alt int) (usbInterface, error)
	Close() error
}

type usbInterface interface {
	InEndpoint(epNum int) (usbInEndpoint, error)
	OutEndpoint(epNum int) (usbOutEndpoint, error)
	Close()
}

type usbInEndpoint interface {
	ReadContext(ctx context.Context, buf []byte) (int, error)
}

type usbOutEndpoint interface {
	WriteContext(ctx context.Context, buf []byte) (int, error)
}

// OpenUSB opens a USB transport.
func OpenUSB(opts ...Option) (*USBTransport, error) {
	c := defaultConfig()
	for _, o := range opts {
		o(c)
	}
	if err := validateUSBConfig(c); err != nil {
		return nil, err
	}

	ctx, err := openUSBContext()
	if err != nil {
		return nil, err
	}
	return openUSBWithContext(ctx, c)
}

func openUSBWithContext(ctx usbContext, c *config) (*USBTransport, error) {
	if err := validateUSBConfig(c); err != nil {
		if ctx != nil {
			_ = ctx.Close()
		}
		return nil, err
	}
	if ctx == nil {
		return nil, errors.New("usb context is nil")
	}

	dev, err := ctx.OpenDeviceWithVIDPID(c.usbVID, c.usbPID)
	if err != nil {
		_ = ctx.Close()
		return nil, fmt.Errorf("open usb device %04x:%04x: %w", c.usbVID, c.usbPID, err)
	}
	if dev == nil {
		_ = ctx.Close()
		return nil, fmt.Errorf("usb device %04x:%04x not found", c.usbVID, c.usbPID)
	}

	if c.usbSerial != "" {
		serial, err := dev.SerialNumber()
		if err != nil {
			_ = closeUSBResources(nil, nil, dev, ctx)
			return nil, fmt.Errorf("read usb serial number: %w", err)
		}
		if serial != c.usbSerial {
			_ = closeUSBResources(nil, nil, dev, ctx)
			return nil, fmt.Errorf("usb serial mismatch: got %q want %q", serial, c.usbSerial)
		}
	}

	usbCfg, err := dev.Config(c.usbConfigNumber)
	if err != nil {
		_ = closeUSBResources(nil, nil, dev, ctx)
		return nil, fmt.Errorf("open usb config %d: %w", c.usbConfigNumber, err)
	}

	intf, err := usbCfg.Interface(c.usbInterfaceNumber, c.usbAltSetting)
	if err != nil {
		_ = closeUSBResources(nil, usbCfg, dev, ctx)
		return nil, fmt.Errorf("claim usb interface %d alt %d: %w", c.usbInterfaceNumber, c.usbAltSetting, err)
	}

	outEndpoint, err := intf.OutEndpoint(endpointNumber(c.usbOutEndpoint))
	if err != nil {
		_ = closeUSBResources(intf, usbCfg, dev, ctx)
		return nil, fmt.Errorf("open usb out endpoint 0x%02x: %w", c.usbOutEndpoint, err)
	}

	inEndpoint, err := intf.InEndpoint(endpointNumber(c.usbInEndpoint))
	if err != nil {
		_ = closeUSBResources(intf, usbCfg, dev, ctx)
		return nil, fmt.Errorf("open usb in endpoint 0x%02x: %w", c.usbInEndpoint, err)
	}

	return &USBTransport{
		ctx:             ctx,
		dev:             dev,
		cfg:             usbCfg,
		intf:            intf,
		in:              inEndpoint,
		out:             outEndpoint,
		transferTimeout: c.usbTransferTimeout,
	}, nil
}

func (t *USBTransport) Write(p []byte) (int, error) {
	if t == nil || t.out == nil {
		return 0, errors.New("usb out endpoint is not initialized")
	}

	ctx, cancel := t.transferContext()
	defer cancel()

	n, err := t.out.WriteContext(ctx, p)
	if err != nil {
		return n, fmt.Errorf("usb write: %w", err)
	}
	return n, nil
}

func (t *USBTransport) Read(p []byte) (int, error) {
	if t == nil || t.in == nil {
		return 0, errors.New("usb in endpoint is not initialized")
	}

	ctx, cancel := t.transferContext()
	defer cancel()

	n, err := t.in.ReadContext(ctx, p)
	if err != nil {
		return n, fmt.Errorf("usb read: %w", err)
	}
	return n, nil
}

// Flush is a no-op for USB bulk transfers.
func (t *USBTransport) Flush() error {
	if t == nil {
		return errors.New("usb transport is nil")
	}
	return nil
}

// Close releases interface, config, device, and context resources.
func (t *USBTransport) Close() error {
	if t == nil {
		return nil
	}

	err := closeUSBResources(t.intf, t.cfg, t.dev, t.ctx)
	t.intf = nil
	t.cfg = nil
	t.dev = nil
	t.ctx = nil
	t.in = nil
	t.out = nil

	return err
}

func (t *USBTransport) transferContext() (context.Context, context.CancelFunc) {
	if t.transferTimeout > 0 {
		return context.WithTimeout(context.Background(), t.transferTimeout)
	}
	return context.WithCancel(context.Background())
}

func closeUSBResources(intf usbInterface, cfg usbConfig, dev usbDevice, ctx usbContext) error {
	var errs []error

	if intf != nil {
		intf.Close()
	}
	if cfg != nil {
		if err := cfg.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close usb config: %w", err))
		}
	}
	if dev != nil {
		if err := dev.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close usb device: %w", err))
		}
	}
	if ctx != nil {
		if err := ctx.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close usb context: %w", err))
		}
	}

	return errors.Join(errs...)
}

func validateUSBConfig(c *config) error {
	if c == nil {
		return errors.New("usb config is nil")
	}
	if c.usbVID == 0 {
		return errors.New("usb vendor ID must be non-zero")
	}
	if c.usbPID == 0 {
		return errors.New("usb product ID must be non-zero")
	}
	if c.usbConfigNumber <= 0 {
		return fmt.Errorf("usb config number must be positive: %d", c.usbConfigNumber)
	}
	if c.usbInterfaceNumber < 0 {
		return fmt.Errorf("usb interface number must be non-negative: %d", c.usbInterfaceNumber)
	}
	if c.usbAltSetting < 0 {
		return fmt.Errorf("usb alt setting must be non-negative: %d", c.usbAltSetting)
	}
	if c.usbTransferTimeout < 0 {
		return fmt.Errorf("usb transfer timeout must be non-negative: %s", c.usbTransferTimeout)
	}
	if err := validateEndpointAddress(c.usbOutEndpoint, false); err != nil {
		return fmt.Errorf("usb out endpoint: %w", err)
	}
	if err := validateEndpointAddress(c.usbInEndpoint, true); err != nil {
		return fmt.Errorf("usb in endpoint: %w", err)
	}
	return nil
}

func validateEndpointAddress(address uint8, in bool) error {
	num := endpointNumber(address)
	if num == 0 {
		return fmt.Errorf("endpoint address 0x%02x has invalid endpoint number", address)
	}

	hasInDirection := address&0x80 != 0
	if hasInDirection != in {
		if in {
			return fmt.Errorf("endpoint address 0x%02x must be IN", address)
		}
		return fmt.Errorf("endpoint address 0x%02x must be OUT", address)
	}

	return nil
}

func endpointNumber(address uint8) int {
	return int(address & 0x0f)
}

func USBPreflightCode(err error) string {
	if err == nil {
		return usbPreflightCodeUnknown
	}

	if errors.Is(err, fs.ErrPermission) ||
		errors.Is(err, os.ErrPermission) ||
		errors.Is(err, syscall.EACCES) ||
		errors.Is(err, syscall.EPERM) {
		return usbPreflightCodePermissionDenied
	}

	if errors.Is(err, fs.ErrNotExist) ||
		errors.Is(err, os.ErrNotExist) ||
		errors.Is(err, syscall.ENOENT) ||
		errors.Is(err, syscall.ENODEV) ||
		errors.Is(err, syscall.ENXIO) {
		return usbPreflightCodeDeviceNotFound
	}

	if errors.Is(err, syscall.EBUSY) {
		return usbPreflightCodeInterfaceBusy
	}

	if errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, os.ErrDeadlineExceeded) ||
		errors.Is(err, syscall.ETIMEDOUT) {
		return usbPreflightCodeTimeout
	}

	errText := strings.ToLower(err.Error())
	if containsAny(errText, "permission denied", "operation not permitted", "libusb_error_access", "bad access") {
		return usbPreflightCodePermissionDenied
	}
	if containsAny(errText, "no such file", "no such device", "not found", "libusb_error_not_found", "libusb_error_no_device") {
		return usbPreflightCodeDeviceNotFound
	}
	if containsAny(errText, "resource busy", "device or resource busy", "libusb_error_busy") {
		return usbPreflightCodeInterfaceBusy
	}
	if containsAny(errText, "timeout", "timed out", "libusb_error_timeout") {
		return usbPreflightCodeTimeout
	}

	return usbPreflightCodeUnknown
}

func containsAny(text string, terms ...string) bool {
	for _, term := range terms {
		if strings.Contains(text, term) {
			return true
		}
	}

	return false
}

// USBReadinessResult holds the result of a USB readiness probe.
type USBReadinessResult struct {
	Ready bool
	Code  string // canonical preflight code if not ready; empty when Ready=true
}

// ProbeUSBReadiness attempts to open the USB context and device to check readiness.
// It returns Ready=true if the device can be opened, or Ready=false with a canonical
// code from USBPreflightCode if it cannot. Resources are always cleaned up.
func ProbeUSBReadiness(opts ...Option) USBReadinessResult {
	c := defaultConfig()
	for _, o := range opts {
		o(c)
	}

	ctx, err := openUSBContext()
	if err != nil {
		return USBReadinessResult{Ready: false, Code: USBPreflightCode(err)}
	}
	defer ctx.Close()

	return probeUSBReadinessWithContext(ctx, c)
}

// probeUSBReadinessWithContext is the testable core of ProbeUSBReadiness.
// It accepts an already-opened usbContext so tests can inject fakes.
func probeUSBReadinessWithContext(ctx usbContext, c *config) USBReadinessResult {
	dev, err := ctx.OpenDeviceWithVIDPID(c.usbVID, c.usbPID)
	if err != nil {
		return USBReadinessResult{Ready: false, Code: USBPreflightCode(err)}
	}
	if dev == nil {
		return USBReadinessResult{Ready: false, Code: usbPreflightCodeDeviceNotFound}
	}
	_ = dev.Close()
	return USBReadinessResult{Ready: true, Code: ""}
}
