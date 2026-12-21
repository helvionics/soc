//go:build soc.stm32wl5x_cm4

package stm32

import (
	"runtime/interrupt"

	stm32 "go.helvionics.tech/soc/mcu/st/stm32/reg"
)

var (
	UART0  = &_UART0
	_UART0 = UART{
		Buffer:            NewRingBuffer(),
		Bus:               stm32.USART2,
		TxAltFuncSelector: 7,
		RxAltFuncSelector: 7,
	}
	UART1  = &_UART1
	_UART1 = UART{
		Buffer:            NewRingBuffer(),
		Bus:               stm32.USART1,
		TxAltFuncSelector: 7,
		RxAltFuncSelector: 7,
	}
	DefaultUART = UART0

	I2C1 = &I2C{
		Bus:             stm32.I2C1,
		AltFuncSelector: 4,
	}
	I2C2 = &I2C{
		Bus:             stm32.I2C2,
		AltFuncSelector: 4,
	}
	I2C0 = I2C1

	SPI3 = &SPI{
		Bus: stm32.SPI3,
	}
)

func init() {
	UART0.Interrupt = interrupt.New(stm32.IRQ_USART2, _UART0.handleInterrupt)
	UART1.Interrupt = interrupt.New(stm32.IRQ_USART1, _UART1.handleInterrupt)
}
