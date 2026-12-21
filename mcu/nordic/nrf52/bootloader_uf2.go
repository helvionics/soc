//go:build soc.nrf52840 && nrf52840_reset_uf2

package nrf52

// EnterBootloader resets the chip into the UF2 bootloader.
func EnterBootloader() {
	EnterUF2Bootloader()
}
