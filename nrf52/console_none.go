//go:build (soc.nrf52832 || soc.nrf52833 || soc.nrf52840) && !serial.usb && !serial.uart

package nrf52

import _ "unsafe"

// InitConsole is a no-op when -serial=none is selected.
func InitConsole(tx, rx Pin) {
	Serial = nullConsole{}
}

//go:linkname putchar runtime.putchar
func putchar(c byte) {}

//go:linkname getchar runtime.getchar
func getchar() byte {
	for {
		consoleYield()
	}
}

//go:linkname buffered runtime.buffered
func buffered() int {
	return 0
}
