//go:build soc.stm32

package stm32

import (
	"errors"
	"runtime"
)

var (
	errNotSupported = errors.New("stm32: not supported on this chip")
	hseBypass       bool
)

// SetHSEBypass configures whether HSE runs in bypass mode (external clock).
//
//go:noheap
func SetHSEBypass(bypass bool) { hseBypass = bypass }

const xtalHz = 8_000_000

const (
	UART_TX_PIN  = NoPin
	UART_RX_PIN  = NoPin
	SDA_PIN         = NoPin
	I2C0_SDA_PIN    = NoPin
	I2C0_SCL_PIN    = NoPin
	UART_ALT_TX_PIN = NoPin
	UART_ALT_RX_PIN = NoPin
	SCL_PIN      = NoPin
	SPI0_SCK_PIN = NoPin
	SPI0_SDO_PIN = NoPin
	SPI0_SDI_PIN = NoPin
	SPI1_SCK_PIN = NoPin
	SPI1_SDO_PIN = NoPin
	SPI1_SDI_PIN = NoPin
)

func gosched() { runtime.Gosched() }
