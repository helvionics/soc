//go:build soc.rp2040 || soc.rp2350

package rp2

import (
	"device/arm"
	"runtime/volatile"
	"unsafe"

	rp "go.helvionics.tech/soc/mcu/raspberrypi/rp2/reg"
)

const numSIOSpinlocks = 32

// resetSpinLocks clears all 32 hardware SIO spinlocks before initRand/initHeap
// so a soft reset cannot leave SPINLOCK25 (TRNG) or runtime spinlocks stuck.
//
//go:noheap
func resetSpinLocks() {
	for i := uint8(0); i < numSIOSpinlocks; i++ {
		(*volatile.Register32)(unsafe.Add(unsafe.Pointer(&rp.SIO.SPINLOCK0), i*4)).Set(0)
	}
}

func rp2SpinLock(id uint8) {
	lock := (*volatile.Register32)(unsafe.Add(unsafe.Pointer(&rp.SIO.SPINLOCK0), id*4))
	for lock.Get() == 0 {
		arm.WFE()
	}
	arm.DMB()
}

func rp2SpinUnlock(id uint8) {
	arm.DMB()
	(*volatile.Register32)(unsafe.Add(unsafe.Pointer(&rp.SIO.SPINLOCK0), id*4)).Set(0)
	arm.SEV()
}

//go:linkname platformSpinLock runtime.platformSpinLock
func platformSpinLock(id uint8) {
	rp2SpinLock(id)
}

//go:linkname platformSpinUnlock runtime.platformSpinUnlock
func platformSpinUnlock(id uint8) {
	rp2SpinUnlock(id)
}
