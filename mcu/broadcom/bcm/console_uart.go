//go:build soc.bcm && !serial.none

package bcm

import _ "unsafe"

// InitConsole initializes the UART console.
func InitConsole(u *UART) {
	u.Configure(UARTConfig{BaudRate: 115200})
	serial = u
}

//go:linkname putchar runtime.putchar
func putchar(c byte) {
	if c == '\n' {
		DefaultUART.WriteByte('\r')
	}
	DefaultUART.WriteByte(c)
}

//go:linkname getchar runtime.getchar
func getchar() byte {
	c, _ := DefaultUART.ReadByte()
	return c
}

//go:linkname buffered runtime.buffered
func buffered() int {
	return DefaultUART.Buffered()
}
