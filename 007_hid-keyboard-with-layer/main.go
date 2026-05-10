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

	keys := []map[machine.Pin]keyboard.Keycode{
		{
			btn1: keyboard.KeyG,
			btn2: keyboard.KeyC,
			btn3: 0,
		},
		{
			btn1: keyboard.KeyS,
			btn2: keyboard.KeySpace,
			btn3: 0,
		},
	}
	layer := 0
	kb := keyboard.Port()
	for {
		for btn, key := range keys[layer] {
			if key == 0 {
				if !btn.Get() {
					layer = 1
				} else {
					layer = 0
				}
			}
			if !btn.Get() {
				kb.Down(key)
			} else {
				kb.Up(key)
			}
		}
	}
}
