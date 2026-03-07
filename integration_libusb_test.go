//go:build integration && libusb
// +build integration,libusb

package tmt88v

import (
	"testing"
)

// TestIntegration_USBStatusAfterPrint prints a test page via USB transport and
// immediately applies the strict status evaluator. The test skips with a
// canonical reason if the USB device is not ready.
func TestIntegration_USBStatusAfterPrint(t *testing.T) {
	result := ProbeUSBReadiness()
	if !result.Ready {
		t.Skipf("USB device not ready (code=%s): skipping libusb integration test", result.Code)
	}

	transport, err := OpenUSB()
	if err != nil {
		t.Skipf("OpenUSB failed (code=%s): %v", USBPreflightCode(err), err)
	}
	defer transport.Close()

	p, err := New(transport)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer p.Close()

	if err := p.Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}

	if err := p.PrintText("Integration: USB print + strict status verify\n"); err != nil {
		t.Fatalf("PrintText: %v", err)
	}

	if err := p.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}

	status, err := p.Status()
	if err != nil {
		t.Fatalf("Status: %v", err)
	}

	if ok, reason := EvaluateStatus(status); !ok {
		t.Fatalf("post-print strict status fault: %s (status=%+v)", reason, status)
	}
}

// TestIntegration_USBReadiness_DeviceNotFound verifies that the readiness probe
// returns a canonical device_not_found code when no USB device is present.
// This test always runs (no hardware required) since it uses a fake context.
func TestIntegration_USBReadiness_DeviceNotFound(t *testing.T) {
	// Use the internal probe function with a fake context that returns nil device.
	ctx := &fakeUSBContext{} // nil device
	result := probeUSBReadinessWithContext(ctx, defaultConfig())
	if result.Ready {
		t.Fatal("expected Ready=false for nil device")
	}
	if result.Code != "device_not_found" {
		t.Fatalf("expected code=device_not_found, got %q", result.Code)
	}
}
