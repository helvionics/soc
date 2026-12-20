//go:build soc.esp32s3 && usbotg

package esp32

// InitUSB initializes the USB-OTG device stack on ESP32-S3.
func InitUSB() { InitUSBOTG() }
