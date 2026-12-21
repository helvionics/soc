//go:build soc.avr && (serial.uart || serial.usb)

package avr

import _ "unsafe"

// InitConsole initializes UART0 as the console selected by -serial=uart.
func InitConsole(tx, rx Pin) {
	UART0.Configure(UARTConfig{TX: tx, RX: rx})
	Serial = UART0
	consoleReady.Set(1)
}

//go:linkname putchar runtime.putchar
func putchar(c byte) {
	if consoleReady.Get() == 0 {
		return
	}
	_ = UART0.WriteByte(c)
}

//go:linkname getchar runtime.getchar
func getchar() byte {
	for {
		if consoleReady.Get() != 0 {
			if b, err := UART0.ReadByte(); err == nil {
				return b
			}
		}
		consoleYield()
	}
}

//go:linkname buffered runtime.buffered
func buffered() int {
	if consoleReady.Get() == 0 {
		return 0
	}
	return UART0.Buffered()
}
