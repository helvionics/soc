//go:build soc.stm32f103

package stm32

import (
	"runtime/interrupt"

	stm32 "github.com/helvionics/soc/mcu/st/stm32/reg"
)

var (
	UART1  = &_UART1
	_UART1 = UART{
		Buffer: NewRingBuffer(),
		Bus:    stm32.USART1,
	}
)

func init() {
	UART1.Interrupt = interrupt.New(stm32.IRQ_USART1, _UART1.handleInterrupt)
}
