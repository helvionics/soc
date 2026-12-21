//go:build soc.stm32g0b1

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
		TxAltFuncSelector: AF1_TIM1_TIM2_TIM3_LPTIM1,
		RxAltFuncSelector: AF1_TIM1_TIM2_TIM3_LPTIM1,
	}
	DefaultUART = UART1

	I2C1 = &I2C{
		Bus:             stm32.I2C1,
		AltFuncSelector: AF6_SPI2_USART3_USART4_I2C1,
	}
	I2C0 = I2C1

	SPI1 = &SPI{
		Bus:             stm32.SPI1,
		AltFuncSelector: AF0_SYSTEM,
	}
	SPI0 = SPI1

	CAN1  = &_CAN1
	_CAN1 = FDCAN{
		Bus:             stm32.FDCAN1,
		TxAltFuncSelect: AF9_FDCAN1_FDCAN2,
		RxAltFuncSelect: AF9_FDCAN1_FDCAN2,
		instance:        0,
	}
	CAN2  = &_CAN2
	_CAN2 = FDCAN{
		Bus:             stm32.FDCAN2,
		TxAltFuncSelect: AF3_FDCAN1_FDCAN2,
		RxAltFuncSelect: AF3_FDCAN1_FDCAN2,
		instance:        1,
	}
)

func init() {
	UART1.Interrupt = interrupt.New(stm32.IRQ_USART2_LPUART2, _UART1.handleInterrupt)
}
