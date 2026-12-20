//go:build soc.stm32g0b1

package stm32

import (
	"runtime/interrupt"

	stm32 "github.com/helvionics/soc/mcu/st/stm32/reg"
)

var (
	UART1  = &_UART1
	_UART1 = UART{
		Buffer:            NewRingBuffer(),
		Bus:               stm32.USART2,
		TxAltFuncSelector: AF1_TIM1_TIM2_TIM3_LPTIM1,
		RxAltFuncSelector: AF1_TIM1_TIM2_TIM3_LPTIM1,
	}

	I2C1 = &I2C{
		Bus:             stm32.I2C1,
		AltFuncSelector: AF6_SPI2_USART3_USART4_I2C1,
	}
	I2C0 = I2C1
)

func init() {
	UART1.Interrupt = interrupt.New(stm32.IRQ_USART2_LPUART2, _UART1.handleInterrupt)
}
