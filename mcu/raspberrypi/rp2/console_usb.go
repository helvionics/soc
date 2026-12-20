//go:build (soc.rp2040 || soc.rp2350) && serial.usb

package rp2

import (
	_ "unsafe"

	"github.com/helvionics/soc/hal/usb"
)

// InitConsole initializes the USB CDC console selected by -serial=usb.
func InitConsole(tx, rx Pin) {
	InitUSB()
	Serial = usb.USBCDC
	consoleReady.Set(1)
}

//go:linkname putchar runtime.putchar
func putchar(c byte) {
	if consoleReady.Get() == 0 {
		return
	}
	if usb.USBCDC != nil {
		_ = usb.USBCDC.WriteByte(c)
	}
}

//go:linkname getchar runtime.getchar
func getchar() byte {
	for {
		if consoleReady.Get() != 0 && usb.USBCDC != nil {
			if b, err := usb.USBCDC.ReadByte(); err == nil {
				return b
			}
		}
		consoleYield()
	}
}

//go:linkname buffered runtime.buffered
func buffered() int {
	if consoleReady.Get() == 0 || usb.USBCDC == nil {
		return 0
	}
	return usb.USBCDC.Buffered()
}
