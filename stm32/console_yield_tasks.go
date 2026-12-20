//go:build (soc.stm32) && !scheduler.none

package stm32

import "runtime"

func consoleYield() {
	runtime.Gosched()
}

const hasScheduler = true
