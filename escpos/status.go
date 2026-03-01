package escpos

func RealtimeStatus(n byte) Cmd {
	return Cmd{DLE, EOT, n}
}

func PrinterID(n byte) Cmd {
	return Cmd{GS, 'I', n}
}

func EnableASB(mask byte) Cmd {
	return Cmd{GS, 'a', mask}
}

func RequestStatus(n byte) Cmd {
	return Cmd{GS, 'r', n}
}
