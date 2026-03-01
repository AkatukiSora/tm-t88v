package tmt88v

import (
	"bytes"
	"errors"
	"image"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/AkatukiSora/tm-t88v/escpos"
	"github.com/AkatukiSora/tm-t88v/imaging"
)

type mockPrinterTransport struct {
	writeChunks [][]byte
	readQueue   []byte
	maxWrite    int
	maxRead     int
	flushCount  int
	closed      bool
	writeErr    error
	readErr     error
	flushErr    error
	closeErr    error
}

func (m *mockPrinterTransport) Write(p []byte) (int, error) {
	if m.writeErr != nil {
		return 0, m.writeErr
	}

	n := len(p)
	if m.maxWrite > 0 && n > m.maxWrite {
		n = m.maxWrite
	}

	chunk := make([]byte, n)
	copy(chunk, p[:n])
	m.writeChunks = append(m.writeChunks, chunk)

	return n, nil
}

func (m *mockPrinterTransport) Read(p []byte) (int, error) {
	if len(m.readQueue) == 0 {
		if m.readErr != nil {
			return 0, m.readErr
		}
		return 0, io.EOF
	}

	n := len(p)
	if m.maxRead > 0 && n > m.maxRead {
		n = m.maxRead
	}
	if n > len(m.readQueue) {
		n = len(m.readQueue)
	}

	copy(p, m.readQueue[:n])
	m.readQueue = m.readQueue[n:]

	return n, nil
}

func (m *mockPrinterTransport) Flush() error {
	m.flushCount++
	return m.flushErr
}

func (m *mockPrinterTransport) Close() error {
	m.closed = true
	return m.closeErr
}

func (m *mockPrinterTransport) allWrites() []byte {
	return bytes.Join(m.writeChunks, nil)
}

type zeroWriteTransport struct{}

func (z *zeroWriteTransport) Write([]byte) (int, error) { return 0, nil }
func (z *zeroWriteTransport) Read([]byte) (int, error)  { return 0, io.EOF }
func (z *zeroWriteTransport) Flush() error              { return nil }
func (z *zeroWriteTransport) Close() error              { return nil }

func TestPrinterNewAndOpen(t *testing.T) {
	if _, err := New(nil); err == nil {
		t.Fatalf("New(nil) expected error")
	}

	if _, err := New(&mockPrinterTransport{}, WithTextEncoding("does-not-exist")); err == nil {
		t.Fatalf("New with unsupported encoding expected error")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "device.mock")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close temp file: %v", err)
	}

	p, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := p.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestPrinterTextCommandsAndPartialWrites(t *testing.T) {
	transport := &mockPrinterTransport{maxWrite: 2}
	p, err := New(transport)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if err := p.Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if err := p.SetAlignment(escpos.AlignCenter); err != nil {
		t.Fatalf("SetAlignment: %v", err)
	}
	if err := p.SetBold(true); err != nil {
		t.Fatalf("SetBold: %v", err)
	}
	if err := p.SetUnderline(escpos.UnderlineTwoDot); err != nil {
		t.Fatalf("SetUnderline: %v", err)
	}
	if err := p.SetCharSize(2, 3); err != nil {
		t.Fatalf("SetCharSize: %v", err)
	}
	if err := p.Feed(2); err != nil {
		t.Fatalf("Feed: %v", err)
	}
	if err := p.FeedDots(5); err != nil {
		t.Fatalf("FeedDots: %v", err)
	}
	if err := p.PrintText("ABC"); err != nil {
		t.Fatalf("PrintText: %v", err)
	}

	want := []byte{}
	want = append(want, escpos.Initialize().Bytes()...)
	want = append(want, escpos.SetAlignment(escpos.AlignCenter).Bytes()...)
	want = append(want, escpos.SetBold(true).Bytes()...)
	want = append(want, escpos.SetUnderline(escpos.UnderlineTwoDot).Bytes()...)
	want = append(want, escpos.SetCharacterSize(2, 3).Bytes()...)
	want = append(want, escpos.FeedLines(2).Bytes()...)
	want = append(want, escpos.FeedDots(5).Bytes()...)
	want = append(want, []byte("ABC")...)

	if got := transport.allWrites(); !bytes.Equal(got, want) {
		t.Fatalf("writes mismatch: got %v, want %v", got, want)
	}

	transportPC437 := &mockPrinterTransport{}
	pPC437, err := New(transportPC437, WithTextEncoding("pc437"))
	if err != nil {
		t.Fatalf("New(pc437): %v", err)
	}
	if err := pPC437.PrintText("ABC"); err != nil {
		t.Fatalf("PrintText(pc437): %v", err)
	}

	wantPC437 := []byte{}
	wantPC437 = append(wantPC437, escpos.SelectCodePage(0).Bytes()...)
	wantPC437 = append(wantPC437, []byte("ABC")...)
	if got := transportPC437.allWrites(); !bytes.Equal(got, wantPC437) {
		t.Fatalf("pc437 writes mismatch: got %v, want %v", got, wantPC437)
	}
}

func TestPrinterBarcodeQRCodeImageAndDeviceControl(t *testing.T) {
	transport := &mockPrinterTransport{}
	p, err := New(transport)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if err := p.PrintBarcode(escpos.BarcodeCODE128, []byte("AB")); err != nil {
		t.Fatalf("PrintBarcode: %v", err)
	}
	if err := p.PrintQRCode([]byte("OK")); err != nil {
		t.Fatalf("PrintQRCode: %v", err)
	}
	if err := p.PrintRaster([]byte{0x80, 0x40}, 1, 2, escpos.ImageModeNormal); err != nil {
		t.Fatalf("PrintRaster: %v", err)
	}
	if err := p.PrintImageFromRaster(imaging.Raster{Stride: 1, Height: 2, Data: []byte{0x10, 0x20}}, escpos.ImageModeDoubleWidth); err != nil {
		t.Fatalf("PrintImageFromRaster: %v", err)
	}
	if err := p.Cut(); err != nil {
		t.Fatalf("Cut: %v", err)
	}
	if err := p.PartialCut(); err != nil {
		t.Fatalf("PartialCut: %v", err)
	}
	if err := p.OpenDrawer(); err != nil {
		t.Fatalf("OpenDrawer: %v", err)
	}

	want := []byte{}
	want = append(want, escpos.PrintBarcode(escpos.BarcodeCODE128, []byte("AB")).Bytes()...)
	want = append(want, escpos.BuildQRCode(escpos.QRModel2, 6, escpos.QRECM, []byte("OK")).Bytes()...)
	want = append(want, escpos.RasterImage(escpos.ImageModeNormal, 1, 2, []byte{0x80, 0x40}).Bytes()...)
	want = append(want, escpos.RasterImage(escpos.ImageModeDoubleWidth, 1, 2, []byte{0x10, 0x20}).Bytes()...)
	want = append(want, escpos.FullCut().Bytes()...)
	want = append(want, escpos.PartialCut().Bytes()...)
	want = append(want, escpos.PulseDrawer(escpos.DrawerPin2, 48, 120).Bytes()...)

	if got := transport.allWrites(); !bytes.Equal(got, want) {
		t.Fatalf("writes mismatch: got %v, want %v", got, want)
	}

	if err := p.PrintRaster([]byte{0x80}, 0, 1, escpos.ImageModeNormal); err == nil {
		t.Fatalf("PrintRaster width validation expected error")
	}
	if err := p.PrintRaster([]byte{0x80}, 1, 2, escpos.ImageModeNormal); err == nil {
		t.Fatalf("PrintRaster size mismatch expected error")
	}
}

func TestPrinterStatusAndPrinterID(t *testing.T) {
	transport := &mockPrinterTransport{readQueue: []byte{0x16, 0x4C, 0x6C, 0x6C}}
	p, err := New(transport)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	status, err := p.Status()
	if err != nil {
		t.Fatalf("Status: %v", err)
	}

	if !status.Online || !status.DrawerOpen || !status.CoverOpen || !status.PaperFeedButton || !status.WaitingForOnline {
		t.Fatalf("unexpected status flags: %#v", status)
	}
	if !status.RecoverableError || !status.AutocutterError || !status.UnrecoverableError || !status.AutoRecoverableError {
		t.Fatalf("unexpected error flags: %#v", status)
	}
	if !status.PaperNearEnd || !status.PaperEnd {
		t.Fatalf("unexpected paper flags: %#v", status)
	}

	wantWrites := []byte{}
	wantWrites = append(wantWrites, escpos.RealtimeStatus(1).Bytes()...)
	wantWrites = append(wantWrites, escpos.RealtimeStatus(2).Bytes()...)
	wantWrites = append(wantWrites, escpos.RealtimeStatus(3).Bytes()...)
	wantWrites = append(wantWrites, escpos.RealtimeStatus(4).Bytes()...)
	if got := transport.allWrites(); !bytes.Equal(got, wantWrites) {
		t.Fatalf("status writes mismatch: got %v, want %v", got, wantWrites)
	}
	if transport.flushCount != 4 {
		t.Fatalf("status flush count = %d, want 4", transport.flushCount)
	}

	idTransport := &mockPrinterTransport{readQueue: []byte{0x82, 0xA0, 0x00, '\n'}}
	pID, err := New(idTransport)
	if err != nil {
		t.Fatalf("New(id): %v", err)
	}

	id, err := pID.PrinterID()
	if err != nil {
		t.Fatalf("PrinterID: %v", err)
	}
	if id != "あ" {
		t.Fatalf("PrinterID decode mismatch: got %q, want %q", id, "あ")
	}

	if got := idTransport.allWrites(); !bytes.Equal(got, escpos.PrinterID(1).Bytes()) {
		t.Fatalf("printer id writes mismatch: got %v, want %v", got, escpos.PrinterID(1).Bytes())
	}
	if idTransport.flushCount != 1 {
		t.Fatalf("printer id flush count = %d, want 1", idTransport.flushCount)
	}
}

func TestPrinterLifecycleAndWriteErrors(t *testing.T) {
	transport := &mockPrinterTransport{}
	p, err := New(transport)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if err := p.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if transport.flushCount != 1 {
		t.Fatalf("flush count = %d, want 1", transport.flushCount)
	}

	if err := p.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if !transport.closed {
		t.Fatalf("close was not propagated to transport")
	}

	p2, err := New(&zeroWriteTransport{})
	if err != nil {
		t.Fatalf("New zeroWriteTransport: %v", err)
	}
	if err := p2.Init(); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("Init short write: got %v, want wrapped %v", err, io.ErrShortWrite)
	}
}

func TestPrinterNewMethodsExist(t *testing.T) {
	transport := &mockPrinterTransport{}
	p, err := New(transport)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := p.SetFont(escpos.FontA); err != nil {
		t.Fatalf("SetFont: %v", err)
	}
}

func TestPrinterSetFont(t *testing.T) {
	transport := &mockPrinterTransport{}
	p, err := New(transport)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if err := p.SetFont(escpos.FontB); err != nil {
		t.Fatalf("SetFont: %v", err)
	}

	want := escpos.SelectFont(escpos.FontB).Bytes()
	if got := transport.allWrites(); !bytes.Equal(got, want) {
		t.Fatalf("SetFont writes: got %v, want %v", got, want)
	}
}

func TestPrinterFeedAndCut(t *testing.T) {
	transport := &mockPrinterTransport{}
	p, err := New(transport)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if err := p.FeedAndCut(); err != nil {
		t.Fatalf("FeedAndCut: %v", err)
	}

	// FeedAndCut = Feed(3) + Cut(); verify non-empty output
	if len(transport.allWrites()) == 0 {
		t.Fatal("FeedAndCut: no bytes written")
	}
}

func TestPrinterPrintImage(t *testing.T) {
	transport := &mockPrinterTransport{}
	p, err := New(transport)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	img := image.NewGray(image.Rect(0, 0, 4, 4))
	if err := p.PrintImage(img); err != nil {
		t.Fatalf("PrintImage: %v", err)
	}

	if len(transport.allWrites()) == 0 {
		t.Fatal("PrintImage: no bytes written")
	}
}

func TestPrinterOpenDrawerPin(t *testing.T) {
	transport := &mockPrinterTransport{}
	p, err := New(transport)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if err := p.OpenDrawerPin(escpos.DrawerPin5); err != nil {
		t.Fatalf("OpenDrawerPin: %v", err)
	}

	want := escpos.PulseDrawer(escpos.DrawerPin5, defaultOpenDrawerOnTime, defaultOpenDrawerOffTime).Bytes()
	if got := transport.allWrites(); !bytes.Equal(got, want) {
		t.Fatalf("OpenDrawerPin writes: got %v, want %v", got, want)
	}
}

func TestPrinterWithPaperWidthAndDithering(t *testing.T) {
	// verify options are accepted without error
	transport := &mockPrinterTransport{}
	p, err := New(transport, WithPaperWidth(384), WithDithering(true))
	if err != nil {
		t.Fatalf("New with options: %v", err)
	}

	if p.paperWidth != 384 {
		t.Fatalf("paperWidth: got %d, want 384", p.paperWidth)
	}
	if !p.dithering {
		t.Fatal("dithering: expected true")
	}
}
