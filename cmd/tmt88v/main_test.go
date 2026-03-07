package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"syscall"
	"testing"

	tmt88v "github.com/AkatukiSora/tm-t88v"
)

func TestUSBPreflight_USBOpenErrorIncludesCanonicalCode(t *testing.T) {
	err := formatUSBOpenError(fmt.Errorf("open usb device %04x:%04x: %w", 0x04b8, 0x0202, syscall.EPERM))
	if err == nil {
		t.Fatal("expected annotated error")
	}

	msg := err.Error()
	if !strings.Contains(msg, "code=permission_denied") {
		t.Fatalf("expected code=permission_denied in message, got %q", msg)
	}
	if strings.Count(msg, "code=permission_denied") != 1 {
		t.Fatalf("expected exactly one canonical code in message, got %q", msg)
	}
}

func TestUSBPreflight_USBOpenErrorUnknownCodeFallback(t *testing.T) {
	err := formatUSBOpenError(fmt.Errorf("open usb device %04x:%04x: %w", 0x04b8, 0x0202, syscall.EIO))
	if err == nil {
		t.Fatal("expected annotated error")
	}

	msg := err.Error()
	if !strings.Contains(msg, "code=unknown") {
		t.Fatalf("expected code=unknown in message, got %q", msg)
	}
	if strings.Count(msg, "code=unknown") != 1 {
		t.Fatalf("expected exactly one canonical code in message, got %q", msg)
	}
}

func TestRunStatus_USBLPRejectedWithoutUSBFlag(t *testing.T) {
	// status on a usblp path without -u must fail fast with guidance
	code := run([]string{"-d", "/dev/usb/lp0", "status"})
	if code == 0 {
		t.Fatal("expected non-zero exit code when usblp path used without -u flag")
	}
}

func TestRunStatus_USBRouteSelected(t *testing.T) {
	// With -u flag, the USB transport path is taken.
	// Without hardware the open will fail, but the error must mention USB transport.
	old := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w
	code := run([]string{"-u", "status"})
	w.Close()
	os.Stderr = old
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(r)
	if code == 0 {
		t.Fatal("expected non-zero exit (no hardware present)")
	}
	if !strings.Contains(buf.String(), "USB transport") {
		t.Fatalf("expected USB transport error in stderr, got: %q", buf.String())
	}
}

// fakeTransport is a controllable Transport for CLI tests.
// It returns statusBytes (4 bytes) in sequence for each Read call.
type fakeTransport struct {
	statusBytes []byte // queued read bytes
	writeErr    error
	readErr     error
	flushErr    error
	closed      bool
}

func (f *fakeTransport) Write(p []byte) (int, error) {
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	return len(p), nil
}

func (f *fakeTransport) Read(p []byte) (int, error) {
	if f.readErr != nil {
		return 0, f.readErr
	}
	if len(f.statusBytes) == 0 {
		return 0, fmt.Errorf("fakeTransport: no more status bytes")
	}
	n := copy(p, f.statusBytes)
	f.statusBytes = f.statusBytes[n:]
	return n, nil
}

func (f *fakeTransport) Flush() error { return f.flushErr }
func (f *fakeTransport) Close() error { f.closed = true; return nil }

// onlineClearStatusBytes returns 4 status bytes representing an online printer with no faults.
func onlineClearStatusBytes() []byte {
	// byte 0: printer status — bit3=0 (online), bit2=0 (drawer closed) → 0x12
	// byte 1: offline status — no faults → 0x00
	// byte 2: error status — no errors → 0x00
	// byte 3: paper status — paper ok → 0x00
	return []byte{0x12, 0x00, 0x00, 0x00}
}

// paperEndStatusBytes returns 4 status bytes representing paper-end fault.
func paperEndStatusBytes() []byte {
	// byte 0: online → 0x12
	// byte 1: no offline faults → 0x00
	// byte 2: no error faults → 0x00
	// byte 3: paper end (bits 5-6 = 11) → 0x60
	return []byte{0x12, 0x00, 0x00, 0x60}
}

func TestUSBPrintFlow_StrictStatusPass(t *testing.T) {
	transport := &fakeTransport{statusBytes: onlineClearStatusBytes()}
	p, err := tmt88v.New(transport)
	if err != nil {
		t.Fatalf("tmt88v.New: %v", err)
	}

	// Override openPrinterFn to return our fake printer
	origFn := openPrinterFn
	openPrinterFn = func(_ globalOptions) (*tmt88v.Printer, error) {
		return p, nil
	}
	defer func() { openPrinterFn = origFn }()

	cfg := globalOptions{usb: true}
	err = runUSBPrintCommand(cfg, func(p *tmt88v.Printer) error {
		return nil // no-op action
	})
	if err != nil {
		t.Fatalf("expected no error for clear status, got: %v", err)
	}
}

func TestUSBPrintFlow_StrictStatusFailsOnFault(t *testing.T) {
	transport := &fakeTransport{statusBytes: paperEndStatusBytes()}
	p, err := tmt88v.New(transport)
	if err != nil {
		t.Fatalf("tmt88v.New: %v", err)
	}

	// Override openPrinterFn to return our fake printer
	origFn := openPrinterFn
	openPrinterFn = func(_ globalOptions) (*tmt88v.Printer, error) {
		return p, nil
	}
	defer func() { openPrinterFn = origFn }()

	cfg := globalOptions{usb: true}
	err = runUSBPrintCommand(cfg, func(p *tmt88v.Printer) error {
		return nil // no-op action
	})
	if err == nil {
		t.Fatal("expected error for paper_end fault, got nil")
	}
	if !strings.Contains(err.Error(), "paper_end") {
		t.Fatalf("expected paper_end in error, got: %v", err)
	}
}
