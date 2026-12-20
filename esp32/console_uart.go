//go:build (soc.esp32 || soc.esp32s3 || soc.esp32c3 || soc.esp32c5 || soc.esp32c6 || soc.esp32h2 || soc.esp32p4) && (serial.uart || (soc.esp32 && serial.usb))

package esp32

import _ "unsafe"

// InitConsole initializes UART0 on tx/rx as the console selected by -serial=uart.
func InitConsole(tx, rx Pin) {
	_ = UART0.Configure(UARTConfig{TX: tx, RX: rx})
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
