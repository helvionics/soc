//go:build soc.rp2350 && scheduler.cores

package rp2

import (
	"device/arm"
	"runtime/interrupt"
	"runtime/volatile"
	"unsafe"

	rp "go.helvionics.tech/soc/mcu/raspberrypi/rp2/reg"
)

const (
	rp2SIOFIFOCommandGC uint32 = iota + 1
	rp2SIOFIFOCommandFlashSafe
)

//go:linkname platformSecondaryCoreMain runtime.platformSecondaryCoreMain
func platformSecondaryCoreMain()

//go:linkname platformGCParkReady runtime.platformGCParkReady
func platformGCParkReady()

//go:linkname platformGCScanStack runtime.platformGCScanStack
func platformGCScanStack()

//go:linkname platformGCResumeAck runtime.platformGCResumeAck
func platformGCResumeAck()

//go:linkname exportedFuncPtr runtime.exportedFuncPtr
func exportedFuncPtr(func()) uintptr

//go:extern __isr_vector
var isrVector [0]uint32

//go:extern _stack_top
var stack0TopSymbol [0]byte

//go:extern _stack1_top
var stack1TopSymbol [0]byte

//go:noheap
func initCoreForSMP() {
	// Cortex-M33 must treat exclusive accesses as external so atomics work across cores.
	rp.PPB.SetACTLR_EXTEXCLALL(1)
}

//go:linkname platformCurrentCPU runtime.platformCurrentCPU
func platformCurrentCPU() uint32 {
	return rp.SIO.CPUID.Get()
}

//go:linkname platformCoreWait runtime.platformCoreWait
func platformCoreWait() {
	arm.WFE()
	arm.EnableInterrupts(0)
	_ = arm.DisableInterrupts()
}

//go:linkname platformWakeCore runtime.platformWakeCore
func platformWakeCore(core uint32) {
	arm.SEV()
}

//go:linkname platformCoreStackTop runtime.platformCoreStackTop
func platformCoreStackTop(core uint32) uintptr {
	switch core {
	case 0:
		return uintptr(unsafe.Pointer(&stack0TopSymbol))
	case 1:
		return uintptr(unsafe.Pointer(&stack1TopSymbol))
	default:
		panic("rp2350: unexpected core")
	}
}

var sioFifoInterrupt = interrupt.New(rp.IRQ_SIO_IRQ_FIFO, handleSIOFifoInterrupt)

var (
	gcSignalWait volatile.Register8
	core1Ready   volatile.Register8
)

func enableSIOFifoInterrupt() {
	sioFifoInterrupt.Enable()
	sioFifoInterrupt.SetPriority(0xff)
}

func sioFifoRValid() bool {
	return rp.SIO.FIFO_ST.Get()&rp.SIO_FIFO_ST_VLD != 0
}

func sioFifoWReady() bool {
	return rp.SIO.FIFO_ST.Get()&rp.SIO_FIFO_ST_RDY != 0
}

func sioFifoDrain() {
	for sioFifoRValid() {
		rp.SIO.FIFO_RD.Get()
	}
}

func sioFifoPushBlocking(data uint32) {
	for !sioFifoWReady() {
	}
	rp.SIO.FIFO_WR.Set(data)
	arm.SEV()
}

func sioFifoPopBlocking() uint32 {
	for !sioFifoRValid() {
		arm.WFE()
	}
	return rp.SIO.FIFO_RD.Get()
}

var core1StartSequence = [...]uint32{
	0, 0, 1,
	uint32(uintptr(unsafe.Pointer(&isrVector))),
	uint32(uintptr(unsafe.Pointer(&stack1TopSymbol))),
	uint32(exportedFuncPtr(runCore1)),
}

//go:linkname platformStartSecondaryCores runtime.platformStartSecondaryCores
func platformStartSecondaryCores() {
	seq := 0
	for {
		cmd := core1StartSequence[seq]
		if cmd == 0 {
			sioFifoDrain()
			arm.SEV()
		}
		sioFifoPushBlocking(cmd)
		if sioFifoPopBlocking() != cmd {
			seq = 0
			continue
		}
		seq++
		if seq >= len(core1StartSequence) {
			break
		}
	}
	enableSIOFifoInterrupt()
	for core1Ready.Get() == 0 {
		arm.WFE()
	}
	secondaryCoresStarted.Store(1)
}

//export tinygo_rp2_runCore1
func runCore1() {
	initCoreForSMP()
	rp.SIO.FIFO_ST.Set(rp.SIO_FIFO_ST_ROE | rp.SIO_FIFO_ST_WOF)
	enableSIOFifoInterrupt()
	core1Ready.Set(1)
	arm.SEV()
	platformSecondaryCoreMain()
}

func handleSIOFifoInterrupt(intr interrupt.Interrupt) {
	rp.SIO.FIFO_ST.Set(rp.SIO_FIFO_ST_ROE | rp.SIO_FIFO_ST_WOF)
	if !sioFifoRValid() {
		return
	}
	switch rp.SIO.FIFO_RD.Get() {
	case rp2SIOFIFOCommandGC:
		platformGCParkReady()
		arm.SEV()

		for gcSignalWait.Get() == 0 {
			arm.WFE()
		}
		gcSignalWait.Set(0)

		platformGCScanStack()
		arm.SEV()

		for gcSignalWait.Get() == 0 {
			arm.WFE()
		}
		gcSignalWait.Set(0)

		platformGCResumeAck()
		arm.SEV()
	case rp2SIOFIFOCommandFlashSafe:
		rp2FlashSafeInterruptHandler()
	}
}

//go:linkname platformGCPauseCore runtime.platformGCPauseCore
func platformGCPauseCore(core uint32) {
	sioFifoPushBlocking(rp2SIOFIFOCommandGC)
}

//go:linkname platformGCSignalCore runtime.platformGCSignalCore
func platformGCSignalCore(core uint32) {
	gcSignalWait.Set(1)
	arm.SEV()
}
