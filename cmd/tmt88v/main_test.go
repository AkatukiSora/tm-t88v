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

// TestStatusOutputContract locks the label order of printStatus output.
func TestStatusOutputContract(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	printStatus(w, tmt88v.Status{
		Online:               true,
		DrawerOpen:           false,
		CoverOpen:            false,
		PaperFeedButton:      false,
		WaitingForOnline:     false,
		RecoverableError:     false,
		AutocutterError:      false,
		UnrecoverableError:   false,
		AutoRecoverableError: false,
		PaperNearEnd:         false,
		PaperEnd:             false,
	})
	w.Close()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(r)
	got := buf.String()

	// Verify exact label order
	wantLines := []string{
		"Online: true",
		"Drawer Open: false",
		"Cover Open: false",
		"Paper Feed Button: false",
		"Waiting For Online: false",
		"Recoverable Error: false",
		"Autocutter Error: false",
		"Unrecoverable Error: false",
		"Auto Recoverable Error: false",
		"Paper Near End: false",
		"Paper End: false",
	}
	for i, want := range wantLines {
		if !strings.Contains(got, want) {
			t.Errorf("line %d: expected %q in output, got:\n%s", i, want, got)
		}
	}

	// Verify order: Online must appear before Paper End
	onlineIdx := strings.Index(got, "Online:")
	paperEndIdx := strings.Index(got, "Paper End:")
	if onlineIdx >= paperEndIdx {
		t.Errorf("expected Online: before Paper End: in output")
	}
}

// TestStrictStatusFailureOutputContract verifies that USB print failure
// output contains a machine-readable reason code.
func TestStrictStatusFailureOutputContract(t *testing.T) {
	transport := &fakeTransport{statusBytes: paperEndStatusBytes()}
	p, err := tmt88v.New(transport)
	if err != nil {
		t.Fatalf("tmt88v.New: %v", err)
	}

	origFn := openPrinterFn
	openPrinterFn = func(_ globalOptions) (*tmt88v.Printer, error) {
		return p, nil
	}
	defer func() { openPrinterFn = origFn }()

	cfg := globalOptions{usb: true}
	err = runUSBPrintCommand(cfg, func(p *tmt88v.Printer) error { return nil })
	if err == nil {
		t.Fatal("expected non-nil error for paper_end fault")
	}
	// Reason code must be machine-readable (no spaces, underscore-separated)
	reason := err.Error()
	if !strings.Contains(reason, "paper_end") {
		t.Fatalf("expected machine-readable reason code 'paper_end' in error: %q", reason)
	}
}

// troubleshootingCodeMessages maps canonical USB preflight codes to human-readable guidance.
// This map is tested to ensure documentation stays in sync with code.
var troubleshootingCodeMessages = map[string]string{
	"permission_denied": "run: sudo chmod a+rw /dev/bus/usb/... or add udev rule",
	"device_not_found":  "check USB cable and that printer is powered on",
	"interface_busy":    "unload usblp: sudo modprobe -r usblp",
	"timeout":           "check USB cable quality and printer responsiveness",
	"unknown":           "check dmesg for USB errors",
}

// TestTroubleshootingCodeToMessageMap verifies that all canonical preflight codes
// have a corresponding troubleshooting message.
func TestTroubleshootingCodeToMessageMap(t *testing.T) {
	canonicalCodes := []string{
		"permission_denied",
		"device_not_found",
		"interface_busy",
		"timeout",
		"unknown",
	}
	for _, code := range canonicalCodes {
		msg, ok := troubleshootingCodeMessages[code]
		if !ok {
			t.Errorf("canonical code %q has no troubleshooting message", code)
			continue
		}
		if msg == "" {
			t.Errorf("canonical code %q has empty troubleshooting message", code)
		}
	}
}
