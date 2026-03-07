package main

import (
	"fmt"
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
