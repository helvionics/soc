//go:build (soc.esp32 || soc.esp32s3) && scheduler.cores

package esp32

import (
	"device"
	"runtime/interrupt"
	"runtime/volatile"
	"sync/atomic"
	"unsafe"

	esp "github.com/helvionics/soc/mcu/espressif/esp32/reg"
)

const crossCoreCPUInterrupt = 3

var crossCoreInterrupt interrupt.Interrupt

//go:linkname platformCurrentCPU runtime.platformCurrentCPU
func platformCurrentCPU() uint32 {
	return esp.CurrentCPU()
}

//go:linkname interruptEnableLocal runtime/interrupt.enableLocal
func interruptEnableLocal(mask uint32)

var core0EnableRequest atomic.Uint32

//go:linkname enableInterruptOnCore0 runtime.enableInterruptOnCore0
func enableInterruptOnCore0(num uintptr) {
	bit := uint32(1) << num
	core0EnableRequest.Or(bit)
	signalCore(0, 1)
	for core0EnableRequest.Load()&bit != 0 {
		spinLoopWait()
	}
}

const (
	flashParkIdle    = 0
	flashParkLocked  = 1
	flashParkRelease = 2
)

var (
	flashSafeLock     atomic.Uint32
	flashPauseRequest [2]atomic.Uint32
	flashParkState    uint32
)

//export tinygo_flashPark
func tinygo_flashPark(state *uint32)

//go:linkname espEnterFlashSafeSection runtime.espEnterFlashSafeSection
func espEnterFlashSafeSection() (interrupt.State, bool) {
	if secondaryCoresStarted.Load() == 0 {
		return interrupt.Disable(), false
	}
	for !flashSafeLock.CompareAndSwap(0, 1) {
		spinLoopWait()
	}
	state := interrupt.Disable()
	other := 1 - esp.CurrentCPU()
	flashPauseRequest[other].Store(1)
	signalCore(other, 1)
	for volatile.LoadUint32(&flashParkState) != flashParkLocked {
		spinLoopWait()
	}
	return state, true
}

//go:linkname espExitFlashSafeSection runtime.espExitFlashSafeSection
func espExitFlashSafeSection(state interrupt.State, multicore bool) {
	if multicore {
		volatile.StoreUint32(&flashParkState, flashParkRelease)
		for volatile.LoadUint32(&flashParkState) != flashParkIdle {
			spinLoopWait()
		}
		flashSafeLock.Store(0)
	}
	interrupt.Restore(state)
}

func crossCoreHandler(interrupt.Interrupt) {
	core := esp.CurrentCPU()
	signalCore(core, 0)
	if core == 0 {
		if mask := core0EnableRequest.Load(); mask != 0 {
			interruptEnableLocal(mask)
			core0EnableRequest.And(^mask)
		}
	}
	if gcPauseRequest[core].Swap(0) != 0 {
		gcInterruptHandler(core)
	}
	if flashPauseRequest[core].Swap(0) != 0 {
		state := interrupt.Disable()
		tinygo_flashPark(&flashParkState)
		interrupt.Restore(state)
	}
}

//export ets_set_appcpu_boot_addr
func ets_set_appcpu_boot_addr(addr uintptr)

//go:extern call_start_cpu1
var call_start_cpu1 [0]byte

//go:linkname platformStartSecondaryCores runtime.platformStartSecondaryCores
func platformStartSecondaryCores() {
	initCore1()
	signalCore(0, 0)
	signalCore(1, 0)
	crossCoreInterrupt = interrupt.New(crossCoreCPUInterrupt, crossCoreHandler)
	_ = crossCoreInterrupt.Enable()

	esp.RTC_CNTL.SetOPTIONS0_SW_STALL_APPCPU_C0(0)
	esp.RTC_CNTL.SetSW_CPU_STALL_SW_STALL_APPCPU_C1(0)
	resetCore1()
	ets_set_appcpu_boot_addr(uintptr(unsafe.Pointer(&call_start_cpu1)))

	for core1Started.Load() == 0 {
		spinLoopWait()
	}
	secondaryCoresStarted.Store(1)
}

//export tinygo_runCore1
func runCore1() {
	interruptInit()
	interruptEnableLocal(1 << crossCoreCPUInterrupt)
	core1Started.Store(1)
	platformSecondaryCoreMain()
}

//go:linkname platformCoreWait runtime.platformCoreWait
func platformCoreWait() {
	device.Asm("waiti 0")
	interrupt.Disable()
}
