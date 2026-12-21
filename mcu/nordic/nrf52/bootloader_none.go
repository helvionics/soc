//go:build (soc.nrf52832 || soc.nrf52833 || soc.nrf52840) && !(soc.nrf52840 && nrf52840_reset_uf2)

package nrf52

// EnterBootloader resets the chip into the bootloader if supported.
func EnterBootloader() {}
