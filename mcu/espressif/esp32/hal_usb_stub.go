//go:build soc.esp32 || soc.esp32c3 || soc.esp32c5 || soc.esp32c6 || soc.esp32h2 || soc.esp32p4 || (soc.esp32s3 && !usbotg)

package esp32

// InitUSB is a no-op when programmable USB-OTG is not enabled.
func InitUSB() {}
