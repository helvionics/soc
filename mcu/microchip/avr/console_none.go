//go:build soc.avr && !serial.uart && !serial.usb

package avr

import _ "unsafe"

// InitConsole disables the serial console when -serial=none is selected.
func InitConsole(tx, rx Pin) {
	Serial = nil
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
func buffered() int { return 0 }
