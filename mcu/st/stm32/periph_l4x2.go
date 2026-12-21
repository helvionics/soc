//go:build soc.stm32l4x2

package stm32

import (
	"runtime/interrupt"

	stm32 "go.helvionics.tech/soc/mcu/st/stm32/reg"
)

var (
	UART1  = &_UART1
	_UART1 = UART{
		Buffer:            NewRingBuffer(),
		Bus:               stm32.USART2,
		TxAltFuncSelector: 7,
		RxAltFuncSelector: 3,
	}
	DefaultUART = UART1

	I2C1 = &I2C{
		Bus:             stm32.I2C1,
		AltFuncSelector: 4,
	}
	I2C0 = I2C1

	SPI1 = &SPI{
		Bus:             stm32.SPI1,
		AltFuncSelector: 5,
	}
	SPI0 = SPI1
)

func init() {
	UART1.Interrupt = interrupt.New(stm32.IRQ_USART2, _UART1.handleInterrupt)
}
