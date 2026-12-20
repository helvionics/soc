//go:build soc.stm32 && (serial.uart || (!(soc.stm32f4 || soc.stm32h7) && serial.usb))

package stm32

import _ "unsafe"

var consoleUART *UART

// InitConsole initializes uart on tx/rx as the console selected by -serial=uart.
func InitConsole(uart *UART, tx, rx Pin) {
	if uart == nil {
		return
	}
	uart.Configure(UARTConfig{TX: tx, RX: rx})
	consoleUART = uart
	Serial = uart
	consoleReady.Set(1)
}

//go:linkname putchar runtime.putchar
func putchar(c byte) {
	if consoleReady.Get() == 0 || consoleUART == nil {
		return
	}
	_ = consoleUART.WriteByte(c)
}

//go:linkname getchar runtime.getchar
func getchar() byte {
	for {
		if consoleReady.Get() != 0 && consoleUART != nil {
			if b, err := consoleUART.ReadByte(); err == nil {
				return b
			}
		}
		consoleYield()
	}
}

//go:linkname buffered runtime.buffered
func buffered() int {
	if consoleReady.Get() == 0 || consoleUART == nil {
		return 0
	}
	return consoleUART.Buffered()
}
