package tmt88v

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"syscall"
	"testing"
	"time"
)

var _ Transport = (*USBTransport)(nil)

func TestUSBTransportRejectsInvalidConfig(t *testing.T) {
	cfg := defaultConfig()
	cfg.usbOutEndpoint = 0x82

	ctx := &fakeUSBContext{}
	_, err := openUSBWithContext(ctx, cfg)
	if err == nil {
		t.Fatal("expected validation error")
	}
	if !strings.Contains(err.Error(), "usb out endpoint") {
		t.Fatalf("unexpected error: %v", err)
	}
	if ctx.opened {
		t.Fatal("context should not open device when config is invalid")
	}
	if !ctx.closed {
		t.Fatal("context should be closed on validation failure")
	}
}

func TestUSBTransportDeviceNotFound(t *testing.T) {
	ctx := &fakeUSBContext{}

	_, err := openUSBWithContext(ctx, defaultConfig())
	if err == nil {
		t.Fatal("expected device not found error")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ctx.opened {
		t.Fatal("expected context to attempt open")
	}
	if !ctx.closed {
		t.Fatal("context should be closed after open failure")
	}
	if ctx.vid != defaultUSBVID || ctx.pid != defaultUSBPID {
		t.Fatalf("unexpected vid/pid: got %04x:%04x", uint16(ctx.vid), uint16(ctx.pid))
	}
}

func TestUSBTransportReadWriteAndClose(t *testing.T) {
	out := &fakeUSBOutEndpoint{}
	in := &fakeUSBInEndpoint{payload: []byte{0x10, 0x20}}
	intf := &fakeUSBInterface{inEndpoint: in, outEndpoint: out}
	usbCfg := &fakeUSBConfig{intf: intf}
	dev := &fakeUSBDevice{serial: "TM88V-001", cfg: usbCfg}
	ctx := &fakeUSBContext{device: dev}

	cfg := defaultConfig()
	cfg.usbVID = 0x1234
	cfg.usbPID = 0x5678
	cfg.usbConfigNumber = 2
	cfg.usbInterfaceNumber = 1
	cfg.usbAltSetting = 3
	cfg.usbOutEndpoint = 0x03
	cfg.usbInEndpoint = 0x84
	cfg.usbSerial = "TM88V-001"
	cfg.usbTransferTimeout = time.Second

	transport, err := openUSBWithContext(ctx, cfg)
	if err != nil {
		t.Fatalf("openUSBWithContext: %v", err)
	}

	writePayload := []byte("hello")
	n, err := transport.Write(writePayload)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if n != len(writePayload) {
		t.Fatalf("Write length: got %d, want %d", n, len(writePayload))
	}
	if len(out.writes) != 1 || !bytes.Equal(out.writes[0], writePayload) {
		t.Fatalf("unexpected writes: %#v", out.writes)
	}
	if !out.deadlineSeen {
		t.Fatal("Write must use timeout-aware context")
	}

	readBuf := make([]byte, 8)
	n, err = transport.Read(readBuf)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if n != 2 {
		t.Fatalf("Read length: got %d, want 2", n)
	}
	if !bytes.Equal(readBuf[:n], []byte{0x10, 0x20}) {
		t.Fatalf("unexpected read data: %v", readBuf[:n])
	}
	if !in.deadlineSeen {
		t.Fatal("Read must use timeout-aware context")
	}

	if err := transport.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if err := transport.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	if !ctx.closed || !dev.closed || !usbCfg.closed || !intf.closed {
		t.Fatalf("resources not closed: ctx=%v dev=%v cfg=%v intf=%v", ctx.closed, dev.closed, usbCfg.closed, intf.closed)
	}
	if ctx.vid != 0x1234 || ctx.pid != 0x5678 {
		t.Fatalf("unexpected open vid/pid: got %04x:%04x", uint16(ctx.vid), uint16(ctx.pid))
	}
	if dev.configNumber != 2 {
		t.Fatalf("unexpected config number: got %d", dev.configNumber)
	}
	if usbCfg.interfaceNumber != 1 || usbCfg.altSetting != 3 {
		t.Fatalf("unexpected interface selection: intf=%d alt=%d", usbCfg.interfaceNumber, usbCfg.altSetting)
	}
	if intf.outNumber != 3 || intf.inNumber != 4 {
		t.Fatalf("unexpected endpoint numbers: out=%d in=%d", intf.outNumber, intf.inNumber)
	}
}

func TestUSBTransportSerialMismatchClosesResources(t *testing.T) {
	dev := &fakeUSBDevice{serial: "ACTUAL"}
	ctx := &fakeUSBContext{device: dev}
	cfg := defaultConfig()
	cfg.usbSerial = "EXPECTED"

	_, err := openUSBWithContext(ctx, cfg)
	if err == nil {
		t.Fatal("expected serial mismatch error")
	}
	if !strings.Contains(err.Error(), "serial mismatch") {
		t.Fatalf("unexpected error: %v", err)
	}
	if !dev.closed {
		t.Fatal("device should be closed when serial mismatch occurs")
	}
	if !ctx.closed {
		t.Fatal("context should be closed when serial mismatch occurs")
	}
}

type fakeUSBContext struct {
	device   usbDevice
	openErr  error
	closeErr error
	vid      uint16
	pid      uint16
	opened   bool
	closed   bool
}

func (f *fakeUSBContext) OpenDeviceWithVIDPID(vid, pid uint16) (usbDevice, error) {
	f.opened = true
	f.vid = vid
	f.pid = pid
	if f.openErr != nil {
		return nil, f.openErr
	}
	return f.device, nil
}

func (f *fakeUSBContext) Close() error {
	f.closed = true
	return f.closeErr
}

type fakeUSBDevice struct {
	serial       string
	serialErr    error
	cfg          usbConfig
	configErr    error
	configNumber int
	closeErr     error
	closed       bool
}

func (f *fakeUSBDevice) SerialNumber() (string, error) {
	if f.serialErr != nil {
		return "", f.serialErr
	}
	return f.serial, nil
}

func (f *fakeUSBDevice) Config(cfgNum int) (usbConfig, error) {
	f.configNumber = cfgNum
	if f.configErr != nil {
		return nil, f.configErr
	}
	return f.cfg, nil
}

func (f *fakeUSBDevice) Close() error {
	f.closed = true
	return f.closeErr
}

type fakeUSBConfig struct {
	intf            usbInterface
	interfaceErr    error
	closeErr        error
	interfaceNumber int
	altSetting      int
	closed          bool
}

func (f *fakeUSBConfig) Interface(num, alt int) (usbInterface, error) {
	f.interfaceNumber = num
	f.altSetting = alt
	if f.interfaceErr != nil {
		return nil, f.interfaceErr
	}
	return f.intf, nil
}

func (f *fakeUSBConfig) Close() error {
	f.closed = true
	return f.closeErr
}

type fakeUSBInterface struct {
	inEndpoint  usbInEndpoint
	outEndpoint usbOutEndpoint
	inErr       error
	outErr      error
	inNumber    int
	outNumber   int
	closed      bool
}

func (f *fakeUSBInterface) InEndpoint(epNum int) (usbInEndpoint, error) {
	f.inNumber = epNum
	if f.inErr != nil {
		return nil, f.inErr
	}
	return f.inEndpoint, nil
}

func (f *fakeUSBInterface) OutEndpoint(epNum int) (usbOutEndpoint, error) {
	f.outNumber = epNum
	if f.outErr != nil {
		return nil, f.outErr
	}
	return f.outEndpoint, nil
}

func (f *fakeUSBInterface) Close() {
	f.closed = true
}

type fakeUSBInEndpoint struct {
	payload      []byte
	err          error
	deadlineSeen bool
}

func (f *fakeUSBInEndpoint) ReadContext(ctx context.Context, buf []byte) (int, error) {
	_, f.deadlineSeen = ctx.Deadline()
	if f.err != nil {
		return 0, f.err
	}
	return copy(buf, f.payload), nil
}

type fakeUSBOutEndpoint struct {
	writes       [][]byte
	err          error
	deadlineSeen bool
}

func (f *fakeUSBOutEndpoint) WriteContext(ctx context.Context, buf []byte) (int, error) {
	_, f.deadlineSeen = ctx.Deadline()
	if f.err != nil {
		return 0, f.err
	}
	f.writes = append(f.writes, append([]byte(nil), buf...))
	return len(buf), nil
}

func TestUSBTransportCloseAggregatesErrors(t *testing.T) {
	transport := &USBTransport{
		ctx:  &fakeUSBContext{closeErr: errors.New("context")},
		dev:  &fakeUSBDevice{closeErr: errors.New("device")},
		cfg:  &fakeUSBConfig{closeErr: errors.New("config")},
		intf: &fakeUSBInterface{},
	}

	err := transport.Close()
	if err == nil {
		t.Fatal("expected close error")
	}
	if !strings.Contains(err.Error(), "close usb config") || !strings.Contains(err.Error(), "close usb device") || !strings.Contains(err.Error(), "close usb context") {
		t.Fatalf("unexpected close error: %v", err)
	}
}

func TestUSBPreflight_ClassifiesKnownErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "permission denied via wrapped open failure",
			err:  fmt.Errorf("open usb device %04x:%04x: %w", defaultUSBVID, defaultUSBPID, syscall.EACCES),
			want: "permission_denied",
		},
		{
			name: "device not found via wrapped claim failure",
			err:  fmt.Errorf("claim usb interface %d alt %d: %w", defaultUSBInterface, defaultUSBAltSetting, syscall.ENODEV),
			want: "device_not_found",
		},
		{
			name: "interface busy via wrapped claim failure",
			err:  fmt.Errorf("claim usb interface %d alt %d: %w", defaultUSBInterface, defaultUSBAltSetting, syscall.EBUSY),
			want: "interface_busy",
		},
		{
			name: "timeout via wrapped read failure",
			err:  fmt.Errorf("usb read: %w", context.DeadlineExceeded),
			want: "timeout",
		},
		{
			name: "permission denied via wrapped libusb text",
			err:  fmt.Errorf("open usb device %04x:%04x: %w", defaultUSBVID, defaultUSBPID, errors.New("LIBUSB_ERROR_ACCESS")),
			want: "permission_denied",
		},
		{
			name: "timeout via wrapped libusb text",
			err:  fmt.Errorf("open usb device %04x:%04x: %w", defaultUSBVID, defaultUSBPID, errors.New("libusb_error_timeout")),
			want: "timeout",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := USBPreflightCode(tt.err)
			if got != tt.want {
				t.Fatalf("USBPreflightCode(%v) = %q, want %q", tt.err, got, tt.want)
			}
		})
	}
}

func TestUSBPreflight_UnknownErrorFallsBack(t *testing.T) {
	err := fmt.Errorf("open usb device %04x:%04x: %w", defaultUSBVID, defaultUSBPID, errors.New("boom"))
	got := USBPreflightCode(err)
	if got != "unknown" {
		t.Fatalf("USBPreflightCode(%v) = %q, want %q", err, got, "unknown")
	}
}

func TestUSBPreflight_NilErrorFallsBack(t *testing.T) {
	if got := USBPreflightCode(nil); got != "unknown" {
		t.Fatalf("USBPreflightCode(nil) = %q, want %q", got, "unknown")
	}
}

func TestUSBReadinessProbe_Ready(t *testing.T) {
	dev := &fakeUSBDevice{serial: "TM88V-001", cfg: &fakeUSBConfig{intf: &fakeUSBInterface{}}}
	ctx := &fakeUSBContext{device: dev}
	result := probeUSBReadinessWithContext(ctx, defaultConfig())
	if !result.Ready {
		t.Fatalf("expected Ready=true, got code=%q", result.Code)
	}
	if result.Code != "" {
		t.Fatalf("expected empty Code for ready result, got %q", result.Code)
	}
}

func TestUSBReadinessProbe_PermissionDenied(t *testing.T) {
	ctx := &fakeUSBContext{openErr: syscall.EACCES}
	result := probeUSBReadinessWithContext(ctx, defaultConfig())
	if result.Ready {
		t.Fatal("expected Ready=false for permission denied")
	}
	if result.Code != "permission_denied" {
		t.Fatalf("expected code=permission_denied, got %q", result.Code)
	}
}

func TestUSBReadinessProbe_InterfaceBusy(t *testing.T) {
	ctx := &fakeUSBContext{openErr: syscall.EBUSY}
	result := probeUSBReadinessWithContext(ctx, defaultConfig())
	if result.Ready {
		t.Fatal("expected Ready=false for interface busy")
	}
	if result.Code != "interface_busy" {
		t.Fatalf("expected code=interface_busy, got %q", result.Code)
	}
}

func TestUSBReadinessProbe_DeviceNotFound(t *testing.T) {
	// fakeUSBContext with nil device simulates device not found
	ctx := &fakeUSBContext{} // device is nil
	result := probeUSBReadinessWithContext(ctx, defaultConfig())
	if result.Ready {
		t.Fatal("expected Ready=false for device not found")
	}
	if result.Code != "device_not_found" {
		t.Fatalf("expected code=device_not_found, got %q", result.Code)
	}
}
