//go:build soc.esp32p4 && serial.usb

package esp32

// FlushSerial sends any pending USB serial data.
func FlushSerial() {
	if _USBCDC.txPending {
		_USBCDC.flush()
	}
}
