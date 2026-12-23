//go:build (soc.rp2040 || soc.rp2350) && scheduler.cores

package rp2

import (
	"device/arm"
	"runtime/interrupt"
	"runtime/volatile"
	"sync/atomic"
	_ "unsafe" // required for //go:section
)

const (
	rp2FlashSafeIdle uint8 = iota
	rp2FlashSafeLocked
	rp2FlashSafeRelease
)

const flashSafeSpinlockID = 24

var (
	rp2FlashSafeState     volatile.Register8
	secondaryCoresStarted atomic.Uint32
)

func rp2EnterFlashSafeSection() (interrupt.State, bool) {
	multicore := secondaryCoresStarted.Load() != 0
	if !multicore {
		return interrupt.Disable(), false
	}

	rp2SpinLock(flashSafeSpinlockID)

	state := interrupt.Disable()
	rp2FlashSafeState.Set(rp2FlashSafeIdle)
	sioFifoPushBlocking(rp2SIOFIFOCommandFlashSafe)

	for rp2FlashSafeState.Get() != rp2FlashSafeLocked {
		arm.WFE()
	}
	return state, true
}

func rp2ExitFlashSafeSection(state interrupt.State, multicore bool) {
	if multicore {
		rp2FlashSafeState.Set(rp2FlashSafeRelease)
		arm.SEV()

		for rp2FlashSafeState.Get() != rp2FlashSafeIdle {
			arm.WFE()
		}
		rp2SpinUnlock(flashSafeSpinlockID)
	}
	interrupt.Restore(state)
}

//go:section .ramfuncs
func rp2FlashSafeInterruptHandler() {
	state := interrupt.Disable()

	rp2FlashSafeState.Set(rp2FlashSafeLocked)
	arm.SEV()

	for rp2FlashSafeState.Get() == rp2FlashSafeLocked {
		arm.WFE()
	}

	rp2FlashSafeState.Set(rp2FlashSafeIdle)
	arm.SEV()

	interrupt.Restore(state)
}
