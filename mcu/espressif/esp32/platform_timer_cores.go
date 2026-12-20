//go:build (soc.esp32 || soc.esp32s3 || soc.esp32p4) && scheduler.cores

package esp32

import (
	"device"
	"runtime/interrupt"
	"sync/atomic"
	"unsafe"
)

//go:linkname platformSecondaryCoreMain runtime.platformSecondaryCoreMain
func platformSecondaryCoreMain()

//go:linkname platformGCParkReady runtime.platformGCParkReady
func platformGCParkReady()

//go:linkname platformGCScanStack runtime.platformGCScanStack
func platformGCScanStack()

//go:linkname platformGCResumeAck runtime.platformGCResumeAck
func platformGCResumeAck()

//go:linkname platformSleepWoken runtime.platformSleepWoken
func platformSleepWoken(core uint32) bool

//go:extern _stack_top
var stack0TopSymbol [0]byte

//go:extern _stack1_top
var stack1TopSymbol [0]byte

var (
	ticksLock             atomic.Uint32
	core1Started          atomic.Uint32
	secondaryCoresStarted atomic.Uint32
	gcPauseRequest        [2]atomic.Uint32
	gcSignalWait          [2]atomic.Uint32
)

func spinLoopWait() {
	device.Asm("nop")
}

func lockTicks() interrupt.State {
	mask := interrupt.Disable()
	for !ticksLock.CompareAndSwap(0, 1) {
		spinLoopWait()
	}
	return mask
}

func unlockTicks(mask interrupt.State) {
	ticksLock.Store(0)
	interrupt.Restore(mask)
}

func sleepWokenCheck(core uint32) bool {
	return platformSleepWoken(core)
}

//go:linkname platformWakeCore runtime.platformWakeCore
func platformWakeCore(core uint32) {
	signalCore(core, 1)
}

//go:linkname platformGCPauseCore runtime.platformGCPauseCore
func platformGCPauseCore(core uint32) {
	gcPauseRequest[core].Store(1)
	signalCore(core, 1)
}

//go:linkname platformGCSignalCore runtime.platformGCSignalCore
func platformGCSignalCore(core uint32) {
	gcSignalWait[core].Store(1)
}

//go:linkname platformCoreStackTop runtime.platformCoreStackTop
func platformCoreStackTop(core uint32) uintptr {
	switch core {
	case 0:
		return uintptr(unsafe.Pointer(&stack0TopSymbol))
	case 1:
		return uintptr(unsafe.Pointer(&stack1TopSymbol))
	default:
		panic("esp32: unexpected core")
	}
}

func gcWaitForSignal(core uint32) {
	for gcSignalWait[core].Swap(0) == 0 {
		spinLoopWait()
	}
}

func gcInterruptHandler(core uint32) {
	platformGCParkReady()
	gcWaitForSignal(core)
	platformGCScanStack()
	gcWaitForSignal(core)
	platformGCResumeAck()
}
