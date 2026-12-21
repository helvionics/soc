//go:build soc.mimxrt1062 && serial.uart

package imxrt

import _ "unsafe"

var consoleUART *UART

// InitConsole initializes uart on tx/rx as the console selected by -serial=uart.
func InitConsole(uart *UART, tx, rx Pin) {
	if uart == nil {
		return
	}
	_ = uart.Configure(UARTConfig{TX: tx, RX: rx})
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
