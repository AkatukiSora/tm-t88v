package tmt88v

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/AkatukiSora/tm-t88v/encoding"
	"github.com/AkatukiSora/tm-t88v/escpos"
	"github.com/AkatukiSora/tm-t88v/imaging"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/transform"
)

const (
	defaultQRCodeSize        = 6
	defaultOpenDrawerOnTime  = 48
	defaultOpenDrawerOffTime = 120
	defaultCutFeedLines      = 6
	printerIDReadBufferSize  = 256
)

type Printer struct {
	transport  Transport
	encoder    encoding.Encoder
	paperWidth int
	dithering  bool
}

func New(transport Transport, opts ...Option) (*Printer, error) {
	if transport == nil {
		return nil, errors.New("printer transport is nil")
	}

	cfg := defaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	encName := cfg.textEncoding
	if encName == "" {
		encName = defaultTextEncoding
	}

	enc, err := encoding.NewEncoder(encName)
	if err != nil {
		return nil, fmt.Errorf("create printer encoder %q: %w", encName, err)
	}

	return &Printer{transport: transport, encoder: enc, paperWidth: cfg.paperWidth, dithering: cfg.dithering}, nil
}

func Open(path string, opts ...Option) (*Printer, error) {
	transport, err := OpenFile(path, opts...)
	if err != nil {
		return nil, fmt.Errorf("open file transport %q: %w", path, err)
	}

	p, err := New(transport, opts...)
	if err != nil {
		_ = transport.Close()
		return nil, err
	}

	return p, nil
}

func (p *Printer) Init() error {
	return p.writeCommand(escpos.Initialize().Bytes())
}

func (p *Printer) PrintText(text string) error {
	if err := p.ensureReady(); err != nil {
		return err
	}

	encoded, err := p.encoder.Encode(text)
	if err != nil {
		return fmt.Errorf("encode text: %w", err)
	}

	if p.encoder.CodePage() != 255 {
		if err := p.writeCommand(escpos.SelectCodePage(int(p.encoder.CodePage())).Bytes()); err != nil {
			return fmt.Errorf("select code page: %w", err)
		}
	}

	if len(encoded) == 0 {
		return nil
	}

	return p.writeCommand(encoded)
}

func (p *Printer) Raw(data []byte) error {
	if err := p.ensureReady(); err != nil {
		return err
	}
	if len(data) == 0 {
		return nil
	}
	return p.writeCommand(data)
}

func (p *Printer) SetAlignment(alignment escpos.Alignment) error {
	return p.writeCommand(escpos.SetAlignment(alignment).Bytes())
}

func (p *Printer) SetBold(enabled bool) error {
	return p.writeCommand(escpos.SetBold(enabled).Bytes())
}

func (p *Printer) SetUnderline(mode escpos.Underline) error {
	return p.writeCommand(escpos.SetUnderline(mode).Bytes())
}

func (p *Printer) SetCharSize(width, height uint8) error {
	return p.writeCommand(escpos.SetCharacterSize(width, height).Bytes())
}

func (p *Printer) Feed(lines int) error {
	return p.writeCommand(escpos.FeedLines(lines).Bytes())
}

func (p *Printer) FeedDots(dots int) error {
	return p.writeCommand(escpos.FeedDots(dots).Bytes())
}

func (p *Printer) PrintBarcode(system escpos.BarcodeSystem, data []byte) error {
	return p.writeCommand(escpos.PrintBarcode(system, data).Bytes())
}

func (p *Printer) PrintQRCode(data []byte) error {
	return p.writeCommand(escpos.BuildQRCode(escpos.QRModel2, defaultQRCodeSize, escpos.QRECM, data).Bytes())
}

func (p *Printer) PrintRaster(data []byte, width, height int, mode escpos.ImageMode) error {
	if width <= 0 {
		return errors.New("raster width must be positive")
	}
	if height <= 0 {
		return errors.New("raster height must be positive")
	}
	if width > math.MaxUint16 {
		return fmt.Errorf("raster width exceeds uint16: %d", width)
	}
	if height > math.MaxUint16 {
		return fmt.Errorf("raster height exceeds uint16: %d", height)
	}

	expected := width * height
	if len(data) != expected {
		return fmt.Errorf("raster payload size mismatch: got %d want %d", len(data), expected)
	}

	return p.writeCommand(escpos.RasterImage(mode, uint16(width), uint16(height), data).Bytes())
}

func (p *Printer) PrintImageFromRaster(r imaging.Raster, mode escpos.ImageMode) error {
	if r.Stride <= 0 {
		return errors.New("raster stride must be positive")
	}
	if r.Height <= 0 {
		return errors.New("raster height must be positive")
	}

	return p.PrintRaster(r.Data, r.Stride, r.Height, mode)
}

func (p *Printer) Cut() error {
	return p.writeCommand(escpos.FeedAndFullCut(defaultCutFeedLines).Bytes())
}

func (p *Printer) PartialCut() error {
	return p.writeCommand(escpos.FeedAndPartialCut(defaultCutFeedLines).Bytes())
}

func (p *Printer) OpenDrawer() error {
	return p.writeCommand(escpos.PulseDrawer(escpos.DrawerPin2, defaultOpenDrawerOnTime, defaultOpenDrawerOffTime).Bytes())
}

func (p *Printer) SetFont(f escpos.Font) error {
	return p.writeCommand(escpos.SelectFont(f).Bytes())
}

// PrintImage converts an image.Image to a raster image and prints it.
// It uses the paper width and dithering settings configured via WithPaperWidth and WithDithering.
func (p *Printer) PrintImage(img image.Image) error {
	if img == nil {
		return errors.New("print image: nil image")
	}

	r, err := imaging.ToRaster(img, imaging.ConvertOptions{
		MaxWidth: p.paperWidth,
		Dither:   p.dithering,
	})
	if err != nil {
		return fmt.Errorf("convert image to raster: %w", err)
	}

	return p.PrintImageFromRaster(r, escpos.ImageModeNormal)
}

// OpenDrawerPin kicks the cash drawer using the specified pin.
// Use escpos.DrawerPin2 or escpos.DrawerPin5 to select the connector pin.
func (p *Printer) OpenDrawerPin(pin escpos.DrawerPin) error {
	return p.writeCommand(escpos.PulseDrawer(pin, defaultOpenDrawerOnTime, defaultOpenDrawerOffTime).Bytes())
}

func (p *Printer) Status() (Status, error) {
	if err := p.ensureReady(); err != nil {
		return Status{}, err
	}

	var statusBytes [4]byte
	for i := range statusBytes {
		if err := p.writeAndFlushCommand(escpos.RealtimeStatus(byte(i + 1)).Bytes()); err != nil {
			return Status{}, fmt.Errorf("request status n=%d: %w", i+1, err)
		}
		if err := p.readExact(statusBytes[i : i+1]); err != nil {
			return Status{}, fmt.Errorf("read status n=%d: %w", i+1, err)
		}
	}

	printerStatus := ParsePrinterStatus(statusBytes[0])
	offlineStatus := ParseOfflineStatus(statusBytes[1])
	errorStatus := ParseErrorStatus(statusBytes[2])
	paperStatus := ParsePaperStatus(statusBytes[3])

	return Status{
		Online:               printerStatus.Online,
		DrawerOpen:           printerStatus.DrawerOpen,
		CoverOpen:            offlineStatus.CoverOpen,
		PaperFeedButton:      offlineStatus.PaperFeedButton,
		WaitingForOnline:     offlineStatus.WaitingForOnline,
		RecoverableError:     errorStatus.RecoverableError,
		AutocutterError:      errorStatus.AutocutterError,
		UnrecoverableError:   errorStatus.UnrecoverableError,
		AutoRecoverableError: errorStatus.AutoRecoverableError,
		PaperNearEnd:         paperStatus.PaperNearEnd,
		PaperEnd:             paperStatus.PaperEnd,
	}, nil
}

func (p *Printer) PrinterID() (string, error) {
	if err := p.writeAndFlushCommand(escpos.PrinterID(1).Bytes()); err != nil {
		return "", fmt.Errorf("request printer id: %w", err)
	}

	buf := make([]byte, printerIDReadBufferSize)
	n, err := p.transport.Read(buf)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("read printer id: %w", err)
	}
	if n <= 0 {
		return "", nil
	}

	decoded := decodeBestEffortString(buf[:n])
	return strings.TrimSpace(decoded), nil
}

func (p *Printer) Flush() error {
	if err := p.ensureReady(); err != nil {
		return err
	}

	if err := p.transport.Flush(); err != nil {
		return fmt.Errorf("flush transport: %w", err)
	}

	return nil
}

func (p *Printer) Close() error {
	if err := p.ensureReady(); err != nil {
		return err
	}

	if err := p.transport.Close(); err != nil {
		return fmt.Errorf("close transport: %w", err)
	}

	return nil
}

func (p *Printer) ensureReady() error {
	if p == nil {
		return errors.New("printer is nil")
	}
	if p.transport == nil {
		return errors.New("printer transport is nil")
	}
	if p.encoder == nil {
		return errors.New("printer encoder is nil")
	}

	return nil
}

func (p *Printer) writeCommand(data []byte) error {
	if err := p.ensureReady(); err != nil {
		return err
	}

	if err := p.writeAll(data); err != nil {
		return fmt.Errorf("write command: %w", err)
	}

	return nil
}

func (p *Printer) writeAndFlushCommand(data []byte) error {
	if err := p.writeCommand(data); err != nil {
		return err
	}

	if err := p.transport.Flush(); err != nil {
		return fmt.Errorf("flush command: %w", err)
	}

	return nil
}

func (p *Printer) writeAll(data []byte) error {
	for len(data) > 0 {
		n, err := p.transport.Write(data)
		if err != nil {
			return fmt.Errorf("write transport: %w", err)
		}
		if n <= 0 {
			return io.ErrShortWrite
		}
		data = data[n:]
	}

	return nil
}

func (p *Printer) readExact(buf []byte) error {
	offset := 0
	for offset < len(buf) {
		n, err := p.transport.Read(buf[offset:])
		if n > 0 {
			offset += n
		}
		if err != nil {
			if errors.Is(err, io.EOF) && offset == len(buf) {
				return nil
			}
			if errors.Is(err, io.EOF) {
				return io.ErrUnexpectedEOF
			}
			return err
		}
		if n == 0 {
			return io.ErrNoProgress
		}
	}

	return nil
}

func decodeBestEffortString(raw []byte) string {
	raw = bytes.Trim(raw, "\x00\r\n")
	if len(raw) == 0 {
		return ""
	}

	if utf8.Valid(raw) {
		return string(raw)
	}

	decoded, _, err := transform.Bytes(japanese.ShiftJIS.NewDecoder(), raw)
	if err == nil {
		decoded = bytes.Trim(decoded, "\x00\r\n")
		if utf8.Valid(decoded) {
			return string(decoded)
		}
	}

	return string(raw)
}
