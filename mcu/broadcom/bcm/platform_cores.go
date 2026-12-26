//go:build (soc.bcm2711 || soc.bcm2836 || soc.bcm2837) && scheduler.cores

package bcm

import (
	"device/arm"
	"runtime/volatile"
	"unsafe"

	reg "go.helvionics.tech/soc/mcu/broadcom/bcm/reg"
)

// The conservative and precise GCs must interrupt the other cores, which is not
// supported yet. Use -gc=leaking.

const numCPU = 4

//go:linkname platformSecondaryCoreMain runtime.platformSecondaryCoreMain
func platformSecondaryCoreMain()

//go:linkname platformSleepWoken runtime.platformSleepWoken
func platformSleepWoken(core uint32) bool

//go:linkname platformCurrentCPU runtime.platformCurrentCPU
func platformCurrentCPU() uint32 {
	return uint32(arm.MPIDR()) % numCPU
}

// Implemented in target/broadcom/bcm283x/bcm283x_cores.S.
//
//export bcm283x_start_cores
func startCores(localBase uintptr)

//go:linkname platformStartSecondaryCores runtime.platformStartSecondaryCores
func platformStartSecondaryCores() {
	startCores(reg.LocalBase)
}

// The function that cores 1 to 3 run, on their own system stack.
//
//export tinygo_runSecondaryCore
func runSecondaryCore() {
	platformSecondaryCoreMain()
}

// An event sent before wfe is not lost, because sev sets the event register.
//
//go:linkname platformCoreWait runtime.platformCoreWait
func platformCoreWait() {
	arm.WFE()
}

//go:linkname platformWakeCore runtime.platformWakeCore
func platformWakeCore(core uint32) {
	arm.DSB()
	arm.SEV()
}

//go:linkname platformGCPauseCore runtime.platformGCPauseCore
func platformGCPauseCore(core uint32) {}

//go:linkname platformGCSignalCore runtime.platformGCSignalCore
func platformGCSignalCore(core uint32) {}

//go:linkname platformCoreStackTop runtime.platformCoreStackTop
func platformCoreStackTop(core uint32) uintptr {
	return 0
}

//go:linkname platformSleep runtime.platformSleep
func platformSleep(d uint64) {
	core := platformCurrentCPU()
	end := platformTicks() + d
	for platformTicks() < end && !platformSleepWoken(core) {
	}
}

// Watchdog of the power manager. See Linux drivers/watchdog/bcm2835_wdt.c.
var (
	pmRSTC = (*volatile.Register32)(unsafe.Pointer(uintptr(reg.PeripheralBase + 0x10001c)))
	pmWDOG = (*volatile.Register32)(unsafe.Pointer(uintptr(reg.PeripheralBase + 0x100024)))
)

const (
	pmPassword      = 0x5a000000
	pmRSTCMask      = 0x30
	pmRSTCFullReset = 0x20

	// About 10 ms, so that the UART can send its last bytes.
	pmResetTicks = 655
)

// platformExit resets the chip, because a busy core cannot be stopped in another way.
//
//go:linkname platformExit runtime.platformExit
func platformExit(code int) {
	pmWDOG.Set(pmPassword | pmResetTicks)
	pmRSTC.Set(pmPassword | pmRSTC.Get()&^(pmPassword|pmRSTCMask) | pmRSTCFullReset)
	for {
		arm.WFE()
	}
}
