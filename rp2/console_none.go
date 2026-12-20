//go:build (soc.rp2040 || soc.rp2350) && !serial.usb && !serial.uart

package rp2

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
