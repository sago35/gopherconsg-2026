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

	kb := keyboard.Port()
	for {
		if !btn1.Get() {
			kb.Down(keyboard.KeyG)
		} else {
			kb.Up(keyboard.KeyG)
		}
		if !btn2.Get() {
			kb.Down(keyboard.KeyC)
		} else {
			kb.Up(keyboard.KeyC)
		}
		if !btn3.Get() {
			kb.Down(keyboard.KeyS)
		} else {
			kb.Up(keyboard.KeyS)
		}
	}
}
