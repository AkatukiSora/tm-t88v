package escpos

func PulseDrawer(pin DrawerPin, t1, t2 int) Cmd {
	if pin != DrawerPin2 && pin != DrawerPin5 {
		pin = DrawerPin2
	}

	return Cmd{ESC, 'p', byte(pin), clampByte(t1), clampByte(t2)}
}

func KickDrawer(pin DrawerPin, t1, t2 int) Cmd {
	return PulseDrawer(pin, t1, t2)
}

// RealtimeDrawerKick sends a DLE DC4 realtime command to kick the cash drawer.
// This uses the realtime command path (DLE DC4) rather than the standard ESC p path,
// making it usable even when the printer is in an offline state.
func RealtimeDrawerKick(pin DrawerPin) Cmd {
	if pin != DrawerPin2 && pin != DrawerPin5 {
		pin = DrawerPin2
	}

	return Cmd{DLE, DC4, 0x01, 0x00, byte(pin)}
}
