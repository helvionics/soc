//go:build soc.stm32h753

package stm32

import (
	"runtime/interrupt"

	stm32 "github.com/helvionics/soc/mcu/st/stm32/reg"
)

var (
	UART1  = &_UART1
	_UART1 = UART{
		Buffer:            NewRingBuffer(),
		Bus:               stm32.USART3,
		TxAltFuncSelector: 7,
		RxAltFuncSelector: 7,
	}

	I2C1 = &I2C{
		Bus:             stm32.I2C1,
		AltFuncSelector: AF4_I2C1_2_3_4_USART1,
	}
	I2C0 = I2C1
)

func init() {
	UART1.Interrupt = interrupt.New(stm32.IRQ_USART3, _UART1.handleInterrupt)
}
