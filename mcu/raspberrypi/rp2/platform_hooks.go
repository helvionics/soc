//go:build soc.rp2040 || soc.rp2350

package rp2

import _ "unsafe"

// InitPlatform0 initializes RP2 SMP core state, clocks/timers, and external PSRAM.
// Must be called from the board's runtime.platformInit0 before heap init.
//
//go:noheap
func InitPlatform0() {
	resetSpinLocks()
	initCoreForSMP()
	Init()
	startPSRAM()
}

// InitPlatform1 verifies external PSRAM after heap init.
// Must be called from the board's runtime.platformInit1.
func InitPlatform1() {
	checkPSRAM()
}

//go:linkname platformTicks runtime.platformTicks
func platformTicks() uint64 { return Ticks() }

//go:linkname platformTickNS runtime.platformTickNS
func platformTickNS() uint64 { return 1000 }

//go:linkname platformSleep runtime.platformSleep
func platformSleep(ticks uint64) { sleepPlatform(ticks) }
