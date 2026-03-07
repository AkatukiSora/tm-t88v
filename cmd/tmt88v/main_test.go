package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"syscall"
	"testing"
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
