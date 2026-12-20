//go:build soc.nrf52832 || soc.nrf52833 || soc.nrf52840

package nrf52

import "runtime"

const (
	UART_TX_PIN  = NoPin
	UART_RX_PIN  = NoPin
	SDA_PIN      = NoPin
	SCL_PIN      = NoPin
	SPI0_SCK_PIN = NoPin
	SPI0_SDO_PIN = NoPin
	SPI0_SDI_PIN = NoPin
)

func gosched() { runtime.Gosched() }

// EnterBootloader resets the chip into the bootloader if supported.
func EnterBootloader() {}
