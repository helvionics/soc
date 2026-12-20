//go:build (soc.nrf52832 || soc.nrf52833 || soc.nrf52840) && (serial.uart || ((soc.nrf52832 || soc.nrf52833) && serial.usb))

package nrf52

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
