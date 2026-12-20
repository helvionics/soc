//go:build soc.stm32 && !soc.stm32f1 && !soc.stm32l5 && !soc.stm32wlx && !soc.stm32g0 && !soc.stm32u5 && !soc.stm32u0 && !soc.stm32h7

package stm32

import (
	stm32 "github.com/helvionics/soc/mcu/st/stm32/reg"
	"runtime/volatile"
)

func getEXTIConfigRegister(pin uint8) *volatile.Register32 {
	switch (pin & 0xf) / 4 {
	case 0:
		return &stm32.SYSCFG.EXTICR1
	case 1:
		return &stm32.SYSCFG.EXTICR2
	case 2:
		return &stm32.SYSCFG.EXTICR3
	case 3:
		return &stm32.SYSCFG.EXTICR4
	}
	return nil
}

func enableEXTIConfigRegisters() {
	// Enable SYSCFG
	stm32.RCC.APB2ENR.SetBits(stm32.RCC_APB2ENR_SYSCFGEN)
}
