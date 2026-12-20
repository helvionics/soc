//go:build (soc.rp2040 || soc.rp2350) && scheduler.none

package rp2

import "device/arm"

func consoleYield() {
	arm.Asm("wfe")
}
