package main

import (
	"machine"
	"machine/usb/hid/keyboard"
)

func main() {
	btn := machine.BUTTON
	btn.Configure(machine.PinConfig{Mode: machine.PinInputPullup})
	kb := keyboard.Port()
	for {
		if !btn.Get() {
			kb.Down(keyboard.KeyG)
		} else {
			kb.Up(keyboard.KeyG)
		}
	}
}
