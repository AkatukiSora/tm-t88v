package escpos

type PrintDirection byte

const (
	PrintDirectionLeftToRight PrintDirection = 0
	PrintDirectionBottomToTop PrintDirection = 1
	PrintDirectionRightToLeft PrintDirection = 2
	PrintDirectionTopToBottom PrintDirection = 3
)

func EnterPageMode() Cmd {
	return Cmd{ESC, 'L'}
}

func ExitPageMode() Cmd {
	return Cmd{ESC, 'S'}
}

func SetPrintDirection(direction PrintDirection) Cmd {
	if direction < PrintDirectionLeftToRight || direction > PrintDirectionTopToBottom {
		direction = PrintDirectionLeftToRight
	}

	return Cmd{ESC, 'T', byte(direction)}
}

func SetPrintArea(x, y, width, height uint16) Cmd {
	xL, xH := splitLE16(x)
	yL, yH := splitLE16(y)
	dxL, dxH := splitLE16(width)
	dyL, dyH := splitLE16(height)

	return Cmd{ESC, 'W', xL, xH, yL, yH, dxL, dxH, dyL, dyH}
}

func PrintAndFeed() Cmd {
	return Cmd{FF}
}

func CancelPageData() Cmd {
	return Cmd{ESC, FF}
}
