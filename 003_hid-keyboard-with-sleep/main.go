package main

import (
	"machine/usb/hid/keyboard"
	"time"
)

func main() {
	kb := keyboard.Port()
	time.Sleep(3 * time.Second)
	kb.Press(keyboard.KeyS)
}
