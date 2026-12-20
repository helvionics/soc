//go:build (soc.stm32) && scheduler.none

package stm32

import "device/arm"

func consoleYield() {
	arm.Asm("wfe")
}

const hasScheduler = false
