//go:build soc.nrf52832 || soc.nrf52833

package nrf52

// InitUSB is a no-op on nRF52832 and nRF52833 (no hardware USBD).
func InitUSB() {}
