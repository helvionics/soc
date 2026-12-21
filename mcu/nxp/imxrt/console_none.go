//go:build soc.mimxrt1062 && !serial.usb && !serial.uart

package imxrt

import _ "unsafe"

// InitConsole disables the serial console when -serial=none is selected.
func InitConsole(uart *UART, tx, rx Pin) {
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
