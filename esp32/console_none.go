//go:build (soc.esp32 || soc.esp32s3 || soc.esp32c3 || soc.esp32c5 || soc.esp32c6 || soc.esp32h2 || soc.esp32p4) && !serial.usb && !serial.uart

package esp32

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
