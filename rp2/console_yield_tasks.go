//go:build (soc.rp2040 || soc.rp2350) && !scheduler.none

package rp2

import "runtime"

func consoleYield() {
	runtime.Gosched()
}
