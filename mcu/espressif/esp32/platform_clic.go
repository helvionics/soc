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

func (intc) Number(mcause uintptr) uint32 {
	num := mcause&0x3f - esp.CLICExtIntrNumOffset
	if num >= numCPUInterrupts {
		return 0
	}
	return uint32(num)
}

func (intc) Mask(num uint32) (priority uint32) {
	priority = uint32(esp.CLIC.Priority(uintptr(num)))
	esp.CLIC.SetPriority(uintptr(num), disableThreshold)
	return priority
}

func (intc) Clear(num uint32) { esp.CLIC.ClearPending(uintptr(num)) }

func (intc) Handle(num uint32) {
	core := clicCurrentCPU() & 1
	interruptDepth[core]++
	callHandler(int(num))
	interruptDepth[core]--
	interruptPending.Set(1)
}

func (intc) Unmask(num, priority uint32) { esp.CLIC.SetPriority(uintptr(num), uint8(priority)) }

// The CLIC keeps the previous interrupt level in mcause.
func (intc) ReturnCause(mcause uintptr) uintptr { return mcause }
