//go:build soc.esp32c6 || soc.esp32h2

package esp32

import (
	"device/riscv"
	"runtime/interrupt"
	"runtime/volatile"
	"unsafe"

	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

const (
	defaultThreshold       = 5
	disableThreshold       = 0
	timerAlarmCPUInterrupt = 9
)

//go:extern _vector_table
var _vector_table [0]uintptr

var (
	interruptPending    volatile.Register8
	timerAlarmInterrupt interrupt.Interrupt
)

func boardInit0()
func boardInit1()

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	boardInit1()
}

func interruptInit() {
	riscv.DisableInterrupts()
	for i := 1; i < 32; i++ {
		esp.PLIC_MX.MXINT_PRI[i].Set(0)
	}
	esp.PLIC_MX.MXINT_THRESH.Set(defaultThreshold)
	riscv.MTVEC.Set((uintptr(unsafe.Pointer(&_vector_table))) | 1)
	riscv.MIE.Set(0xffffffff)
	riscv.MSTATUS.SetBits(riscv.MSTATUS_MIE)
}

//go:linkname platformInterruptEnable runtime/interrupt.platformInterruptEnable
func platformInterruptEnable(num int) int {
	if num < 1 || num > 31 {
		return -1
	}
	mask := riscv.DisableInterrupts()
	esp.PLIC_MX.MXINT_ENABLE.SetBits(1 << uint(num))
	esp.PLIC_MX.MXINT_TYPE.SetBits(1 << uint(num))
	esp.PLIC_MX.MXINT_PRI[num].Set(defaultThreshold)
	esp.PLIC_MX.MXINT_CLEAR.SetBits(1 << uint(num))
	esp.PLIC_MX.MXINT_CLEAR.ClearBits(1 << uint(num))
	riscv.Fence()
	riscv.EnableInterrupts(mask)
	return 0
}

func timerAlarmHandler(interrupt.Interrupt) {
	esp.TIMG0.INT_CLR.Set(esp.TIMG_INT_CLR_T0)
}

func initTimerInterrupt() {
	esp.INTERRUPT_CORE0.CORE_0_INTR_MAP[esp.IRQ_TG0_T0_LEVEL].Set(timerAlarmCPUInterrupt)
	esp.TIMG0.INT_ENA.SetBits(esp.TIMG_INT_ENA_T0)
	timerAlarmInterrupt = interrupt.New(timerAlarmCPUInterrupt, timerAlarmHandler)
	_ = timerAlarmInterrupt.Enable()
	esp.PLIC_MX.MXINT_PRI[timerAlarmCPUInterrupt].Set(10)
}

//go:linkname platformSleep runtime.platformSleep
func platformSleep(ticks uint64) {
	FlushSerial()
	target := readTimerTicks() + ticks
	for readTimerTicks() < target {
		interruptPending.Set(0)
		esp.TIMG0.T[0].ALARMLO.Set(uint32(target))
		esp.TIMG0.T[0].ALARMHI.Set(uint32(target >> 32))
		esp.TIMG0.T[0].CONFIG.SetBits(esp.TIMG_T_CONFIG_ALARM_EN)
		for interruptPending.Get() == 0 {
			if readTimerTicks() >= target {
				return
			}
		}
	}
}

//export handleInterrupt
func handleInterrupt() {
	mcause := riscv.MCAUSE.Get()
	exception := mcause&(1<<31) == 0
	interruptNumber := uint32(mcause & 0x1f)

	if !exception && interruptNumber > 0 {
		mstatus := riscv.MSTATUS.Get()
		mepc := riscv.MEPC.Get()
		reg := &esp.PLIC_MX.MXINT_PRI[interruptNumber]
		thresholdSave := reg.Get()
		reg.Set(disableThreshold)
		riscv.Fence()

		interruptBit := uint32(1 << interruptNumber)
		if esp.PLIC_MX.MXINT_TYPE.Get()&interruptBit != 0 {
			esp.PLIC_MX.MXINT_CLEAR.SetBits(interruptBit)
			esp.PLIC_MX.MXINT_CLEAR.ClearBits(interruptBit)
		} else {
			esp.PLIC_MX.MXINT_CLEAR.ClearBits(interruptBit)
		}

		riscv.MSTATUS.SetBits(riscv.MSTATUS_MIE)
		callHandler(int(interruptNumber))
		interruptPending.Set(1)
		riscv.MSTATUS.ClearBits(riscv.MSTATUS_MIE)

		reg.Set(thresholdSave)
		riscv.Fence()
		riscv.MCAUSE.Set(0)
		riscv.MSTATUS.Set(mstatus)
		riscv.MEPC.Set(mepc)
	} else {
		handleException(mcause)
	}
}
