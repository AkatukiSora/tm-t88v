package escpos

const (
	// NUL is the null control character.
	NUL byte = 0x00
	// EOT is the end-of-transmission control character.
	EOT byte = 0x04
	// HT is the horizontal-tab control character.
	HT byte = 0x09
	// LF is the line-feed control character.
	LF byte = 0x0A
	// FF is the form-feed control character.
	FF byte = 0x0C
	// CR is the carriage-return control character.
	CR byte = 0x0D
	// DLE is the data-link-escape control character.
	DLE byte = 0x10
	// DC4 is the device-control-4 control character.
	DC4 byte = 0x14
	// CAN is the cancel control character.
	CAN byte = 0x18
	// ESC is the escape control character.
	ESC byte = 0x1B
	// FS is the file-separator control character.
	FS byte = 0x1C
	// GS is the group-separator control character.
	GS byte = 0x1D
	// US is the unit-separator control character.
	US byte = 0x1F
)

// Cmd represents an ESC/POS command byte sequence.
type Cmd []byte

// Bytes returns a copy of command bytes.
func (c Cmd) Bytes() []byte {
	return append([]byte(nil), c...)
}

// Append returns a new command with additional bytes.
func (c Cmd) Append(b ...byte) Cmd {
	out := make(Cmd, len(c), len(c)+len(b))
	copy(out, c)
	return append(out, b...)
}

// Alignment represents ESC a text alignment values.
type Alignment byte

const (
	// AlignLeft aligns text to the left.
	AlignLeft Alignment = 0
	// AlignCenter centers text.
	AlignCenter Alignment = 1
	// AlignRight aligns text to the right.
	AlignRight Alignment = 2
)

// Font represents ESC M character font values.
type Font byte

const (
	// FontA selects Font A.
	FontA Font = 0
	// FontB selects Font B.
	FontB Font = 1
	// FontC selects Font C on printers that support it.
	FontC Font = 2
)

// Underline represents ESC - underline values.
type Underline byte

const (
	// UnderlineOff disables underline.
	UnderlineOff Underline = 0
	// UnderlineOneDot enables one-dot underline.
	UnderlineOneDot Underline = 1
	// UnderlineTwoDot enables two-dot underline.
	UnderlineTwoDot Underline = 2
)

// BarcodeSystem represents GS k barcode system values.
type BarcodeSystem byte

const (
	// BarcodeUPCA selects UPC-A.
	BarcodeUPCA BarcodeSystem = 0
	// BarcodeUPCE selects UPC-E.
	BarcodeUPCE BarcodeSystem = 1
	// BarcodeEAN13 selects EAN/JAN-13.
	BarcodeEAN13 BarcodeSystem = 2
	// BarcodeEAN8 selects EAN/JAN-8.
	BarcodeEAN8 BarcodeSystem = 3
	// BarcodeCODE39 selects CODE39.
	BarcodeCODE39 BarcodeSystem = 4
	// BarcodeITF selects ITF.
	BarcodeITF BarcodeSystem = 5
	// BarcodeCODABAR selects CODABAR (NW-7).
	BarcodeCODABAR BarcodeSystem = 6
	// BarcodeCODE93 selects CODE93.
	BarcodeCODE93 BarcodeSystem = 72
	// BarcodeCODE128 selects CODE128.
	BarcodeCODE128 BarcodeSystem = 73
)

// HRIPosition represents GS H HRI print position values.
type HRIPosition byte

const (
	// HRINone disables HRI text.
	HRINone HRIPosition = 0
	// HRIAbove prints HRI text above bars.
	HRIAbove HRIPosition = 1
	// HRIBelow prints HRI text below bars.
	HRIBelow HRIPosition = 2
	// HRIBoth prints HRI text above and below bars.
	HRIBoth HRIPosition = 3
)

// QRModel represents GS ( k QR model values.
type QRModel byte

const (
	// QRModel1 selects QR model 1.
	QRModel1 QRModel = 1
	// QRModel2 selects QR model 2.
	QRModel2 QRModel = 2
)

// QRErrorCorrection represents GS ( k QR error-correction values.
type QRErrorCorrection byte

const (
	// QRECL sets correction level L.
	QRECL QRErrorCorrection = 48
	// QRECM sets correction level M.
	QRECM QRErrorCorrection = 49
	// QRECQ sets correction level Q.
	QRECQ QRErrorCorrection = 50
	// QRECH sets correction level H.
	QRECH QRErrorCorrection = 51
)

// CutMode represents GS V cut mode values.
type CutMode byte

const (
	// CutFull performs a full cut.
	CutFull CutMode = 0
	// CutPartial performs a partial cut.
	CutPartial CutMode = 1
	// CutFeedFull feeds paper then performs a full cut.
	CutFeedFull CutMode = 65
	// CutFeedPartial feeds paper then performs a partial cut.
	CutFeedPartial CutMode = 66
)

// DrawerPin represents ESC p cash drawer connector pin values.
type DrawerPin byte

const (
	// DrawerPin2 selects connector pin 2.
	DrawerPin2 DrawerPin = 0
	// DrawerPin5 selects connector pin 5.
	DrawerPin5 DrawerPin = 1
)

// ImageMode represents GS v 0 raster image mode values.
type ImageMode byte

const (
	// ImageModeNormal uses normal scaling.
	ImageModeNormal ImageMode = 0
	// ImageModeDoubleWidth doubles width.
	ImageModeDoubleWidth ImageMode = 1
	// ImageModeDoubleHeight doubles height.
	ImageModeDoubleHeight ImageMode = 2
	// ImageModeQuadruple doubles width and height.
	ImageModeQuadruple ImageMode = 3
)
