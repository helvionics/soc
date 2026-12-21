//go:build soc.esp32p4 && scheduler.cores

package esp32

import (
	"device/riscv"
	"runtime/interrupt"
	"sync/atomic"
	"unsafe"

	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

const crossCoreCPUInterrupt = 11

var crossCoreInterrupt interrupt.Interrupt

func signalCore(core, value uint32) {
	esp.HP_SYS.CPU_INTR_FROM_CPU[core].Set(value)
}

//go:linkname platformCurrentCPU runtime.platformCurrentCPU
func platformCurrentCPU() uint32 {
	return uint32(riscv.MHARTID.Get()) % 2
}

var core0EnableRequest atomic.Uintptr

func enableInterruptOnCore0(num uintptr) {
	for !core0EnableRequest.CompareAndSwap(0, num) {
		spinLoopWait()
	}
	signalCore(0, 1)
	for core0EnableRequest.Load() != 0 {
		spinLoopWait()
	}
}

func crossCoreHandler(interrupt.Interrupt) {
	core := platformCurrentCPU()
	signalCore(core, 0)
	if core == 0 {
		if num := core0EnableRequest.Load(); num != 0 {
			interruptEnableLocal(num)
			core0EnableRequest.Store(0)
		}
	}
	if gcPauseRequest[core].Swap(0) != 0 {
		gcInterruptHandler(core)
	}
}

func initCrossCoreInterrupt(core uint32) {
	if core == 0 {
		esp.INTERRUPT_CORE0.CORE_0_INTR_MAP[esp.IRQ_FROM_CPU_INTR0].Set(crossCoreCPUInterrupt + esp.CLICExtIntrNumOffset)
	} else {
		esp.INTERRUPT_CORE1.CORE_1_INTR_MAP[esp.IRQ_FROM_CPU_INTR1].Set(crossCoreCPUInterrupt + esp.CLICExtIntrNumOffset)
	}
	signalCore(core, 0)
	if core == 0 {
		_ = crossCoreInterrupt.Enable()
	} else {
		interruptEnableLocal(crossCoreCPUInterrupt)
	}
}

//export ets_set_appcpu_boot_addr
func ets_set_appcpu_boot_addr(addr uintptr)

//go:extern call_start_cpu1
var call_start_cpu1 [0]byte

//go:linkname platformStartSecondaryCores runtime.platformStartSecondaryCores
func platformStartSecondaryCores() {
	crossCoreInterrupt = interrupt.New(crossCoreCPUInterrupt, crossCoreHandler)
	initCrossCoreInterrupt(0)

	esp.PMU.CPU_SW_STALL.ReplaceBits(0xff, 0xff, esp.PMU_CPU_SW_STALL_HPCORE1_SW_STALL_CODE_Pos)
	for esp.HP_SYS.CPU_CORESTALLED_ST.HasBits(esp.HP_SYS_CPU_CORESTALLED_ST_REG_CORE1_CORESTALLED_ST) {
	}
	esp.HP_SYS_CLKRST.SOC_CLK_CTRL0.SetBits(esp.HP_SYS_CLKRST_SOC_CLK_CTRL0_CORE1_CPU_CLK_EN)
	esp.HP_SYS_CLKRST.HP_RST_EN0.ClearBits(esp.HP_SYS_CLKRST_HP_RST_EN0_RST_EN_CORE1_GLOBAL)
	ets_set_appcpu_boot_addr(uintptr(unsafe.Pointer(&call_start_cpu1)))

	for core1Started.Load() == 0 {
		spinLoopWait()
	}
	secondaryCoresStarted.Store(1)
}

//export tinygo_runCore1
func runCore1() {
	interruptInit()
	initCrossCoreInterrupt(1)
	core1Started.Store(1)
	platformSecondaryCoreMain()
}

//go:linkname platformCoreWait runtime.platformCoreWait
func platformCoreWait() {
	riscv.Asm("wfi")
	riscv.MSTATUS.SetBits(riscv.MSTATUS_MIE)
	riscv.MSTATUS.ClearBits(riscv.MSTATUS_MIE)
}
