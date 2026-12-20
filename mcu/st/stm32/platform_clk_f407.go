//go:build soc.stm32f4 && soc.stm32f407

package stm32

import (
	stm32 "github.com/helvionics/soc/mcu/st/stm32/reg"
)

/*
clock settings

	+-------------+--------------------------------+
	| HSE         | selectable (xtal_8/12/16_mhz)   |
	| SYSCLK      | 168mhz                          |
	| HCLK        | 168mhz                          |
	| APB2(PCLK2) | 84mhz                           |
	| APB1(PCLK1) | 42mhz                           |
	+-------------+--------------------------------+
*/
const HSE_STARTUP_TIMEOUT = 0x0500

// pllCFGR builds the RCC_PLLCFGR value for the current xtal - see RM0090
// Reference Manual pg. 95.
func pllCFGR() uint32 {
	pll := PLLParams168MHz()
	return pll.M | (pll.N << stm32.RCC_PLLCFGR_PLLN_Pos) | (((pll.P >> 1) - 1) << stm32.RCC_PLLCFGR_PLLP_Pos) |
		(1 << stm32.RCC_PLLCFGR_PLLSRC_Pos) | (pll.Q << stm32.RCC_PLLCFGR_PLLQ_Pos)
}
