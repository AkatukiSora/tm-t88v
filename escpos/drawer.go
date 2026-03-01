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
