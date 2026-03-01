//go:build integration
// +build integration

package tmt88v

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/AkatukiSora/tm-t88v/escpos"
	"github.com/AkatukiSora/tm-t88v/imaging"
)

const (
	integrationDeviceEnv        = "TMT88V_DEVICE"
	defaultIntegrationDevice    = "/dev/usb/lp0"
	integrationOperationTimeout = 4 * time.Second
)

var errIntegrationTimeout = errors.New("integration operation timed out")

func TestIntegration_Init(t *testing.T) {
	p := openIntegrationPrinter(t)
	requireIntegrationNoError(t, "Init", runWithTimeout("Init", p.Init))
	requireIntegrationNoError(t, "Flush", runWithTimeout("Flush", p.Flush))
}

func TestIntegration_PrintText(t *testing.T) {
	p := openIntegrationPrinter(t)
	requireIntegrationNoError(t, "Init", runWithTimeout("Init", p.Init))
	requireIntegrationNoError(t, "PrintText", runWithTimeout("PrintText", func() error {
		return p.PrintText("Integration test: PrintText\n")
	}))
	requireIntegrationNoError(t, "Flush", runWithTimeout("Flush", p.Flush))
}

func TestIntegration_PrintBarcode(t *testing.T) {
	p := openIntegrationPrinter(t)
	requireIntegrationNoError(t, "Init", runWithTimeout("Init", p.Init))
	requireIntegrationNoError(t, "PrintBarcode", runWithTimeout("PrintBarcode", func() error {
		return p.PrintBarcode(escpos.BarcodeCODE128, []byte("{B12345"))
	}))
	requireIntegrationNoError(t, "Flush", runWithTimeout("Flush", p.Flush))
}

func TestIntegration_PrintQR(t *testing.T) {
	p := openIntegrationPrinter(t)
	requireIntegrationNoError(t, "Init", runWithTimeout("Init", p.Init))
	requireIntegrationNoError(t, "PrintQRCode", runWithTimeout("PrintQRCode", func() error {
		return p.PrintQRCode([]byte("https://example.com/integration-qr"))
	}))
	requireIntegrationNoError(t, "Flush", runWithTimeout("Flush", p.Flush))
}

func TestIntegration_PrintImage(t *testing.T) {
	p := openIntegrationPrinter(t)
	requireIntegrationNoError(t, "Init", runWithTimeout("Init", p.Init))

	raster, err := imaging.ToRaster(sampleIntegrationImage(), imaging.ConvertOptions{})
	requireIntegrationNoError(t, "ToRaster", err)

	requireIntegrationNoError(t, "PrintImageFromRaster", runWithTimeout("PrintImageFromRaster", func() error {
		return p.PrintImageFromRaster(raster, escpos.ImageModeNormal)
	}))
	requireIntegrationNoError(t, "Flush", runWithTimeout("Flush", p.Flush))
}

func TestIntegration_Status(t *testing.T) {
	p := openIntegrationPrinter(t)
	requireIntegrationNoError(t, "Init", runWithTimeout("Init", p.Init))

	status, err := statusWithTimeout("Status", p.Status)
	requireIntegrationNoError(t, "Status", err)
	t.Logf("printer status: %+v", status)
}

func TestIntegration_Cut(t *testing.T) {
	p := openIntegrationPrinter(t)
	requireIntegrationNoError(t, "Init", runWithTimeout("Init", p.Init))
	requireIntegrationNoError(t, "Cut", runWithTimeout("Cut", p.Cut))
	requireIntegrationNoError(t, "Flush", runWithTimeout("Flush", p.Flush))
}

func TestIntegration_FullReceipt(t *testing.T) {
	p := openIntegrationPrinter(t)
	requireIntegrationNoError(t, "Init", runWithTimeout("Init", p.Init))

	err := runWithTimeout("Receipt.Print", func() error {
		return p.Receipt().
			Header("TM-T88V Integration").
			Text("Task 19 full receipt flow").
			Separator("-").
			LineItem("Coffee", "$3.50").
			LineItem("Cake", "$4.20").
			QRCode("integration://receipt/full").
			Image(sampleIntegrationImage()).
			Feed(2).
			Cut().
			Print()
	})
	requireIntegrationNoError(t, "Receipt.Print", err)
}

func openIntegrationPrinter(t *testing.T) *Printer {
	t.Helper()

	devicePath := strings.TrimSpace(os.Getenv(integrationDeviceEnv))
	if devicePath == "" {
		devicePath = defaultIntegrationDevice
	}

	p, err := Open(devicePath)
	if err != nil {
		if isIntegrationSkippableError(err) {
			t.Skipf("integration printer unavailable at %q: %v", devicePath, err)
		}
		t.Fatalf("open integration printer %q: %v", devicePath, err)
	}

	t.Cleanup(func() {
		if closeErr := runWithTimeout("Close", p.Close); closeErr != nil {
			t.Errorf("close integration printer: %v", closeErr)
		}
	})

	return p
}

func runWithTimeout(name string, fn func() error) error {
	type result struct {
		err error
	}

	resultCh := make(chan result, 1)
	go func() {
		resultCh <- result{err: fn()}
	}()

	select {
	case result := <-resultCh:
		return result.err
	case <-time.After(integrationOperationTimeout):
		return fmt.Errorf("%s: %w after %s", name, errIntegrationTimeout, integrationOperationTimeout)
	}
}

func statusWithTimeout(name string, fn func() (Status, error)) (Status, error) {
	type result struct {
		status Status
		err    error
	}

	resultCh := make(chan result, 1)
	go func() {
		status, err := fn()
		resultCh <- result{status: status, err: err}
	}()

	select {
	case result := <-resultCh:
		return result.status, result.err
	case <-time.After(integrationOperationTimeout):
		return Status{}, fmt.Errorf("%s: %w after %s", name, errIntegrationTimeout, integrationOperationTimeout)
	}
}

func requireIntegrationNoError(t *testing.T, operation string, err error) {
	t.Helper()
	if err == nil {
		return
	}

	if isIntegrationSkippableError(err) {
		t.Skipf("%s skipped because integration device is unavailable: %v", operation, err)
	}

	t.Fatalf("%s: %v", operation, err)
}

func isIntegrationSkippableError(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, os.ErrNotExist) || errors.Is(err, os.ErrPermission) {
		return true
	}

	return errors.Is(err, syscall.ENOENT) ||
		errors.Is(err, syscall.ENODEV) ||
		errors.Is(err, syscall.ENXIO) ||
		errors.Is(err, syscall.EACCES) ||
		errors.Is(err, syscall.EPERM) ||
		errors.Is(err, syscall.EBUSY)
}

func sampleIntegrationImage() image.Image {
	img := image.NewGray(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			if (x+y)%2 == 0 {
				img.SetGray(x, y, color.Gray{Y: 0})
				continue
			}
			img.SetGray(x, y, color.Gray{Y: 255})
		}
	}

	return img
}
