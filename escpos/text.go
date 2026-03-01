package escpos

func Initialize() Cmd {
	return Cmd{ESC, '@'}
}

func SetPrintMode(mode byte) Cmd {
	return Cmd{ESC, '!', mode}
}

func SelectFont(font Font) Cmd {
	return Cmd{ESC, 'M', byte(font)}
}

func SetAlignment(alignment Alignment) Cmd {
	if alignment < AlignLeft || alignment > AlignRight {
		alignment = AlignLeft
	}
	return Cmd{ESC, 'a', byte(alignment)}
}

func SetBold(enabled bool) Cmd {
	return Cmd{ESC, 'E', boolToByte(enabled)}
}

func SetUnderline(mode Underline) Cmd {
	if mode != UnderlineOff && mode != UnderlineOneDot && mode != UnderlineTwoDot {
		mode = UnderlineOff
	}
	return Cmd{ESC, '-', byte(mode)}
}

func SetCharacterSize(width, height uint8) Cmd {
	w := clampMultiplier(width)
	h := clampMultiplier(height)
	n := ((w - 1) << 4) | (h - 1)
	return Cmd{GS, '!', n}
}

func SetInverse(enabled bool) Cmd {
	return Cmd{GS, 'B', boolToByte(enabled)}
}

func SetRotation90(enabled bool) Cmd {
	return Cmd{ESC, 'V', boolToByte(enabled)}
}

func FeedLines(lines int) Cmd {
	return Cmd{ESC, 'd', clampByte(lines)}
}

func FeedDots(dots int) Cmd {
	return Cmd{ESC, 'J', clampByte(dots)}
}

func SelectCodePage(codePage int) Cmd {
	return Cmd{ESC, 't', clampByte(codePage)}
}

func SelectInternationalSet(charset int) Cmd {
	return Cmd{ESC, 'R', clampByte(charset)}
}

func SetLineSpacing(dots int) Cmd {
	return Cmd{ESC, '3', clampByte(dots)}
}

func ResetLineSpacing() Cmd {
	return Cmd{ESC, '2'}
}

func SetTabs(stops ...int) Cmd {
	cmd := Cmd{ESC, 'D'}
	previous := 0
	count := 0

	for _, stop := range stops {
		if stop <= previous || stop <= 0 || stop > 255 {
			continue
		}
		cmd = cmd.Append(byte(stop))
		previous = stop
		count++
		if count == 32 {
			break
		}
	}

	return cmd.Append(NUL)
}

func HorizontalTab() Cmd {
	return Cmd{HT}
}

func LineFeed() Cmd {
	return Cmd{LF}
}

func boolToByte(v bool) byte {
	if v {
		return 1
	}
	return 0
}

func clampByte(v int) byte {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return byte(v)
}

func clampMultiplier(v uint8) byte {
	if v < 1 {
		return 1
	}
	if v > 8 {
		return 8
	}
	return byte(v)
}
