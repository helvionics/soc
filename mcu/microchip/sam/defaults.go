//go:build soc.sam

package sam

import (
	"errors"
	"runtime"

	"go.helvionics.tech/soc/internal/console"
)

const (
	UART_TX_PIN     = NoPin
	UART_RX_PIN     = NoPin
	SDA_PIN         = NoPin
	SCL_PIN         = NoPin
	SPI0_SCK_PIN    = NoPin
	SPI0_SDO_PIN    = NoPin
	SPI0_SDI_PIN    = NoPin
	I2S_SCK_PIN     = NoPin
	I2S_WS_PIN      = NoPin
	I2S_SDO_PIN     = NoPin
	I2S_SDI_PIN     = NoPin
	USBCDC_DM_PIN   = PA24
	USBCDC_DP_PIN   = PA25
	resetMagicValue = 0xf01669ef
	hasScheduler    = console.HasScheduler
)

var ErrUSBBytesRead = errors.New("sam: USB read error")

func gosched() { runtime.Gosched() }
