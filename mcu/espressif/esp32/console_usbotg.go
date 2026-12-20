//go:build soc.esp32s3 && usbotg && serial.usb

package esp32

import (
	_ "unsafe"

	"github.com/helvionics/soc/hal/usb"
)

// InitConsole initializes the ESP32-S3 USB-OTG CDC console selected by -serial=usb -tags=usbotg.
func InitConsole(tx, rx Pin) {
	InitUSBOTG()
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
