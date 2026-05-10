package main

import (
	"machine"
)

func main() {
	btn := machine.BUTTON
	btn.Configure(machine.PinConfig{Mode: machine.PinInputPullup})
	led := machine.LED //machine.LCD_BACKLIGHT // machine.LED
	led.Configure(machine.PinConfig{Mode: machine.PinOutput})
	for {
		if btn.Get() {
			led.High()
		} else {
			led.Low()
		}
	}
}
