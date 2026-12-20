//go:build (soc.nrf52832 || soc.nrf52833 || soc.nrf52840) && scheduler.none

package nrf52

import "device/arm"

func consoleYield() {
	arm.Asm("wfe")
}
