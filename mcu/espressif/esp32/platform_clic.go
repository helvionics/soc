//go:build soc.esp32c5 || soc.esp32p4

package esp32

import (
	"device/riscv"
	"runtime/volatile"
	"unsafe"

	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

const (
	numCPUInterrupts       = 32
	defaultThreshold       = 5
	disableThreshold       = 0
	timerAlarmCPUInterrupt = 9
)

//go:extern _vector_table
var _vector_table [0]uintptr

var (
	interruptDepth   [2]uint32
	interruptPending volatile.Register8
)

func boardInit0()
func boardInit1()

//go:linkname platformInterruptIn runtime/interrupt.platformInterruptIn
func platformInterruptIn() bool {
	return interruptDepth[clicCurrentCPU()&1] != 0
}

func interruptInit() {
	riscv.DisableInterrupts()
	for i := uintptr(1); i < numCPUInterrupts; i++ {
		esp.CLIC.SetPriority(i, 0)
	}
	esp.CLIC.SetThreshold(0)
	riscv.MTVEC.Set((uintptr(unsafe.Pointer(&_vector_table))) | 1)
	riscv.MIE.Set(0xffffffff)
	riscv.MSTATUS.SetBits(riscv.MSTATUS_MIE)
}

func interruptEnableLocal(num uintptr) {
	mask := riscv.DisableInterrupts()
	esp.CLIC.SetEnable(num, true)
	esp.CLIC.SetAttr(num, clicAttr)
	esp.CLIC.SetPriority(num, defaultThreshold)
	esp.CLIC.ClearPending(num)
	riscv.Fence()
	riscv.EnableInterrupts(mask)
}

//go:linkname platformInterruptEnable runtime/interrupt.platformInterruptEnable
func platformInterruptEnable(num int) int {
	if num < 1 || num >= numCPUInterrupts {
		return -1
	}
	if clicCurrentCPU() != 0 {
		enableInterruptOnCore0(uintptr(num))
		return 0
	}
	interruptEnableLocal(uintptr(num))
	return 0
}

//export handleInterrupt
func handleInterrupt() {
	mcause := riscv.MCAUSE.Get()
	exception := mcause&(1<<31) == 0
	interruptNumber := mcause&0x3f - esp.CLICExtIntrNumOffset

	if !exception && interruptNumber > 0 && interruptNumber < numCPUInterrupts {
		mstatus := riscv.MSTATUS.Get()
		mepc := riscv.MEPC.Get()

		thresholdSave := esp.CLIC.Priority(interruptNumber)
		esp.CLIC.SetPriority(interruptNumber, disableThreshold)
		riscv.Fence()
		esp.CLIC.ClearPending(interruptNumber)

		riscv.MSTATUS.SetBits(riscv.MSTATUS_MIE)
		core := clicCurrentCPU() & 1
		interruptDepth[core]++
		callHandler(int(interruptNumber))
		interruptDepth[core]--
		interruptPending.Set(1)
		riscv.MSTATUS.ClearBits(riscv.MSTATUS_MIE)

		esp.CLIC.SetPriority(interruptNumber, thresholdSave)
		riscv.Fence()
		riscv.MCAUSE.Set(mcause)
		riscv.MSTATUS.Set(mstatus)
		riscv.MEPC.Set(mepc)
	} else {
		handleException(mcause)
	}
}
