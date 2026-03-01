package escpos

type BitImageMode byte

const (
	BitImage8Single  BitImageMode = 0
	BitImage8Double  BitImageMode = 1
	BitImage24Single BitImageMode = 32
	BitImage24Double BitImageMode = 33
)

func RasterImage(mode ImageMode, widthBytes, heightDots uint16, data []byte) Cmd {
	xL, xH := splitLE16(widthBytes)
	yL, yH := splitLE16(heightDots)

	cmd := Cmd{GS, 0x76, 0x30, byte(mode), xL, xH, yL, yH}
	return append(cmd, data...)
}

func NVDefine(widthBytes, heightDots uint16, data []byte) Cmd {
	xL, xH := splitLE16(widthBytes)
	yL, yH := splitLE16(heightDots)

	cmd := Cmd{FS, 0x71, 0x01, xL, xH, yL, yH}
	return append(cmd, data...)
}

func NVPrint(index byte, mode ImageMode) Cmd {
	return Cmd{FS, 0x70, index, byte(mode)}
}

func BitImage(mode BitImageMode, widthBytes uint16, data []byte) Cmd {
	nL, nH := splitLE16(widthBytes)

	cmd := Cmd{ESC, 0x2A, byte(mode), nL, nH}
	return append(cmd, data...)
}

func splitLE16(v uint16) (low byte, high byte) {
	return byte(v), byte(v >> 8)
}
