//go:build (soc.esp32c3 || soc.esp32c5 || soc.esp32c6 || soc.esp32h2 || soc.esp32p4 || (soc.esp32s3 && !usbotg)) && serial.usb

package esp32

import _ "unsafe"

// InitConsole initializes the USB Serial/JTAG console selected by -serial=usb.
func InitConsole(tx, rx Pin) {
	_ = USBCDC.Configure(UARTConfig{})
	Serial = USBCDC
	consoleReady.Set(1)
}

//go:linkname putchar runtime.putchar
func putchar(c byte) {
	if consoleReady.Get() == 0 {
		return
	}
	_ = USBCDC.WriteByte(c)
}

//go:linkname getchar runtime.getchar
func getchar() byte {
	for {
		if consoleReady.Get() != 0 {
			if b, err := USBCDC.ReadByte(); err == nil {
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
	return USBCDC.Buffered()
}
