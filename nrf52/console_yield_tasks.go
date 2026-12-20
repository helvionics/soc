//go:build (soc.nrf52832 || soc.nrf52833 || soc.nrf52840) && !scheduler.none

package nrf52

import "runtime"

func consoleYield() {
	runtime.Gosched()
}
