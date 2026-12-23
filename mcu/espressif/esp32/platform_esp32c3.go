//go:build soc.esp32c3

package esp32

import (
	"device/riscv"
	"runtime/interrupt"
	"runtime/volatile"
	"unsafe"

	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

const (
	timerDivider = 2
	nsPerTick    = 25
	timerConfig  = esp.TIMG_T_CONFIG_EN | esp.TIMG_T_CONFIG_INCREASE | timerDivider<<esp.TIMG_T_CONFIG_DIVIDER_Pos

	firstCPUInt      = 1
	lastCPUInt       = 31
	defaultThreshold = 5
	disableThreshold = 0

	timerAlarmCPUInterrupt = 9
)

//go:extern _vector_table
var _vector_table [0]uintptr

var (
	interruptPending    volatile.Register8
	timerAlarmInterrupt interrupt.Interrupt
)

//go:linkname platformPreinit runtime.platformPreinit
//go:noheap
func platformPreinit() {
	// Disable Timer 0 watchdog.
	esp.TIMG0.WDTWPROTECT.Set(0x50D83AA1)
	esp.TIMG0.WDTCONFIG0.Set(0)

	// Disable RTC watchdog.
	esp.RTC_CNTL.WDTWPROTECT.Set(0x50D83AA1)
	esp.RTC_CNTL.WDTCONFIG0.Set(0)

	// Disable super watchdog.
	esp.RTC_CNTL.SWD_WPROTECT.Set(0x8F1D312A)
	esp.RTC_CNTL.SWD_CONF.Set(esp.RTC_CNTL_SWD_CONF_SWD_DISABLE)

	// Switch CPU clock to PLL 160 MHz.
	esp.SYSTEM.SYSCLK_CONF.Set(1 << esp.SYSTEM_SYSCLK_CONF_SOC_CLK_SEL_Pos)
	esp.SYSTEM.CPU_PER_CONF.Set(esp.SYSTEM_CPU_PER_CONF_CPU_WAIT_MODE_FORCE_ON |
		esp.SYSTEM_CPU_PER_CONF_PLL_FREQ_SEL |
		1<<esp.SYSTEM_CPU_PER_CONF_CPUPERIOD_SEL_Pos)
}

// InitPlatform0 configures interrupts and timers.
// Must be called from the board's runtime.platformInit0 before heap init.
//
//go:noheap
func InitPlatform0() {
	interruptInit()
	initTimer()
	initTimerInterrupt()
}

// InitPlatform1 performs post-heap SoC initialization (no-op on ESP32-C3).
func InitPlatform1() {}

func interruptInit() {
	mie := riscv.DisableInterrupts()
	for i := 1; i < len(esp.INTERRUPT_CORE0.CPU_INT_PRI); i++ {
		esp.INTERRUPT_CORE0.CPU_INT_PRI[i].Set(0)
	}
	esp.INTERRUPT_CORE0.CPU_INT_THRESH.Set(defaultThreshold)
	riscv.MTVEC.Set((uintptr(unsafe.Pointer(&_vector_table))) | 1)
	riscv.EnableInterrupts(mie)
}

//go:linkname platformInterruptEnable runtime/interrupt.platformInterruptEnable
func platformInterruptEnable(num int) int {
	if num < firstCPUInt || num > lastCPUInt {
		return -1
	}
	mask := riscv.DisableInterrupts()
	esp.INTERRUPT_CORE0.CPU_INT_ENABLE.SetBits(1 << uint(num))
	esp.INTERRUPT_CORE0.CPU_INT_TYPE.SetBits(1 << uint(num))
	esp.INTERRUPT_CORE0.CPU_INT_PRI[num].Set(defaultThreshold)
	esp.INTERRUPT_CORE0.CPU_INT_CLEAR.SetBits(1 << uint(num))
	esp.INTERRUPT_CORE0.CPU_INT_CLEAR.ClearBits(1 << uint(num))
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
	esp.INTERRUPT_CORE0.CPU_INT_PRI[timerAlarmCPUInterrupt].Set(10)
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

func (intc) Number(mcause uintptr) uint32 { return uint32(mcause & 0x1f) }

func (intc) Mask(num uint32) (priority uint32) {
	priority = esp.INTERRUPT_CORE0.CPU_INT_PRI[num].Get()
	esp.INTERRUPT_CORE0.CPU_INT_PRI[num].Set(disableThreshold)
	return priority
}

func (intc) Clear(num uint32) {
	bit := uint32(1 << num)
	if esp.INTERRUPT_CORE0.CPU_INT_TYPE.Get()&bit != 0 {
		// Edge triggered.
		esp.INTERRUPT_CORE0.CPU_INT_CLEAR.SetBits(bit)
	}
	esp.INTERRUPT_CORE0.CPU_INT_CLEAR.ClearBits(bit)
}

func (intc) Handle(num uint32) {
	callHandler(int(num))
	interruptPending.Set(1)
}

func (intc) Unmask(num, priority uint32) { esp.INTERRUPT_CORE0.CPU_INT_PRI[num].Set(priority) }

func (intc) ReturnCause(uintptr) uintptr { return 0 }
