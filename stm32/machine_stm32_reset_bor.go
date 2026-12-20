//go:build soc.stm32f4 || soc.stm32f7

package stm32

// BORRSTF, RM0090 section 7.3.21 and RM0431 section 5.3.21.
const stm32ResetFlagBOR = 1 << 25
