//go:build soc.stm32g0b1

package stm32

import (
)

func initPlatformChip() {
	initCLK()


	initTickTimer(&TIM3)
}
