package escpos

const (
	barcodeForm1D byte = 'k'

	qrCN        byte = 49
	qrFnModel   byte = 65
	qrFnSize    byte = 67
	qrFnECLevel byte = 69
	qrFnStore   byte = 80
	qrFnPrint   byte = 81
	qrDataMode  byte = 48

	pdf417CN            byte = 48
	pdf417FnColumns     byte = 65
	pdf417FnRows        byte = 66
	pdf417FnModuleWidth byte = 67
	pdf417FnRowHeight   byte = 68
	pdf417FnECLevel     byte = 69
	pdf417FnOptions     byte = 70
	pdf417FnStore       byte = 80
	pdf417FnPrint       byte = 81
	pdf417DataMode      byte = 48
)

func SetBarcodeWidth(width byte) Cmd {
	return Cmd{GS, 'w', width}
}

func SetBarcodeHeight(height byte) Cmd {
	return Cmd{GS, 'h', height}
}

func SetHRIPosition(position HRIPosition) Cmd {
	return Cmd{GS, 'H', byte(position)}
}

func SetHRIFont(font Font) Cmd {
	return Cmd{GS, 'f', byte(font)}
}

func PrintBarcode(system BarcodeSystem, data []byte) Cmd {
	payload := append([]byte(nil), data...)
	cmd := Cmd{GS, barcodeForm1D, byte(system)}

	if usesNULTerminatedBarcode(system) {
		cmd = append(cmd, payload...)
		return append(cmd, NUL)
	}

	if len(payload) > 255 {
		payload = payload[:255]
	}

	cmd = append(cmd, byte(len(payload)))
	return append(cmd, payload...)
}

func SetQRModel(model QRModel) Cmd {
	return gsParenK(qrCN, qrFnModel, byte(model)+48, 0)
}

func SetQRSize(size byte) Cmd {
	return gsParenK(qrCN, qrFnSize, size)
}

func SetQRErrorCorrection(level QRErrorCorrection) Cmd {
	return gsParenK(qrCN, qrFnECLevel, byte(level))
}

func StoreQRData(data []byte) Cmd {
	payload := make([]byte, 1, len(data)+1)
	payload[0] = qrDataMode
	payload = append(payload, data...)
	return gsParenK(qrCN, qrFnStore, payload...)
}

func PrintQR() Cmd {
	return gsParenK(qrCN, qrFnPrint, qrDataMode)
}

func BuildQRCode(model QRModel, size byte, level QRErrorCorrection, data []byte) Cmd {
	out := SetQRModel(model)
	out = append(out, SetQRSize(size)...)
	out = append(out, SetQRErrorCorrection(level)...)
	out = append(out, StoreQRData(data)...)
	return append(out, PrintQR()...)
}

func SetPDF417Columns(columns byte) Cmd {
	return gsParenK(pdf417CN, pdf417FnColumns, columns)
}

func SetPDF417Rows(rows byte) Cmd {
	return gsParenK(pdf417CN, pdf417FnRows, rows)
}

func SetPDF417ModuleWidth(width byte) Cmd {
	return gsParenK(pdf417CN, pdf417FnModuleWidth, width)
}

func SetPDF417RowHeight(height byte) Cmd {
	return gsParenK(pdf417CN, pdf417FnRowHeight, height)
}

func SetPDF417ErrorCorrection(level byte) Cmd {
	return gsParenK(pdf417CN, pdf417FnECLevel, level)
}

func SetPDF417Options(option byte) Cmd {
	return gsParenK(pdf417CN, pdf417FnOptions, option)
}

func StorePDF417Data(data []byte) Cmd {
	payload := make([]byte, 1, len(data)+1)
	payload[0] = pdf417DataMode
	payload = append(payload, data...)
	return gsParenK(pdf417CN, pdf417FnStore, payload...)
}

func PrintPDF417() Cmd {
	return gsParenK(pdf417CN, pdf417FnPrint, pdf417DataMode)
}

func BuildPDF417(data []byte) Cmd {
	out := StorePDF417Data(data)
	return append(out, PrintPDF417()...)
}

func usesNULTerminatedBarcode(system BarcodeSystem) bool {
	return system <= BarcodeCODABAR
}

func gsParenK(cn, fn byte, payload ...byte) Cmd {
	paramLen := len(payload) + 2
	cmd := make(Cmd, 0, 5+paramLen)
	cmd = append(cmd, GS, '(', barcodeForm1D, byte(paramLen), byte(paramLen>>8), cn, fn)
	return append(cmd, payload...)
}
