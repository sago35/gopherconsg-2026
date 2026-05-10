package main

import (
	"machine"
	"machine/usb/hid/keyboard"
)

func main() {
	btn1 := machine.WIO_KEY_A // machine.BUTTON
	btn1.Configure(machine.PinConfig{Mode: machine.PinInputPullup})

	btn2 := machine.WIO_KEY_B
	btn2.Configure(machine.PinConfig{Mode: machine.PinInputPullup})

	btn3 := machine.WIO_KEY_C
	btn3.Configure(machine.PinConfig{Mode: machine.PinInputPullup})

	keys := map[machine.Pin]keyboard.Keycode{
		btn1: keyboard.KeyX,
		btn2: keyboard.KeyY,
		btn3: keyboard.KeyZ,
	}
	kb := keyboard.Port()
	for {
		for btn, key := range keys {
			if !btn.Get() {
				kb.Down(key)
			} else {
				kb.Up(key)
			}
		}
	}
}
