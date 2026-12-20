package esp32

import (
	"errors"
	"runtime"
)

// Default pin fallbacks when a zero pin is passed to Configure.
var (
	UART0_TX_PIN  = NoPin
	UART0_RX_PIN  = NoPin
	SDA_PIN       = NoPin
	SCL_PIN       = NoPin
	SPI1_SCK_PIN  = NoPin
	SPI1_MOSI_PIN = NoPin
	SPI1_MISO_PIN = NoPin
	SPI2_SCK_PIN  = NoPin
	SPI2_MOSI_PIN = NoPin
	SPI2_MISO_PIN = NoPin
)

var errNoByte = errors.New("esp32: no byte read")

func gosched() {
	runtime.Gosched()
}

func flashInRange(off, n, size int64) bool {
	return off >= 0 && n >= 0 && off <= size && n <= size-off
}
