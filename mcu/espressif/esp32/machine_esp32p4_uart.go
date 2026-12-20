//go:build soc.esp32p4 && !serial.usb

package esp32

// FlushSerial is a no-op for UART serial, which writes synchronously.
func FlushSerial() {}
