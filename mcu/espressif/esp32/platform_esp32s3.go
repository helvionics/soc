//go:build soc.esp32s3

package esp32

import (
	"runtime/interrupt"
	_ "unsafe"

	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

const (
	timerDivider = 2
	nsPerTick    = 25
	timerConfig  = esp.TIMG_T_CONFIG_EN | esp.TIMG_T_CONFIG_INCREASE | timerDivider<<esp.TIMG_T_CONFIG_DIVIDER_Pos
)

//go:linkname platformPreinit runtime.platformPreinit
//go:noheap
func platformPreinit() {
	esp.RTC_CNTL.WDTWPROTECT.Set(0x50D83AA1)
	esp.RTC_CNTL.WDTCONFIG0.Set(0)
	esp.RTC_CNTL.WDTWPROTECT.Set(0x0)

	esp.TIMG1.WDTWPROTECT.Set(0x50D83AA1)
	esp.TIMG1.WDTCONFIG0.Set(0)
	esp.TIMG1.WDTWPROTECT.Set(0x0)

	esp.TIMG0.WDTWPROTECT.Set(0x50D83AA1)
	esp.TIMG0.WDTCONFIG0.Set(0)
	esp.TIMG0.WDTWPROTECT.Set(0x0)

	esp.RTC_CNTL.SWD_WPROTECT.Set(0x8F1D312A)
	esp.RTC_CNTL.SWD_CONF.Set(esp.RTC_CNTL_SWD_CONF_SWD_DISABLE)
	esp.RTC_CNTL.SWD_WPROTECT.Set(0x0)

	esp.SYSTEM.SetSYSCLK_CONF_SOC_CLK_SEL(1)
	esp.SYSTEM.SetCPU_PER_CONF_PLL_FREQ_SEL(1)
	esp.SYSTEM.SetCPU_PER_CONF_CPUPERIOD_SEL(1)
	for i := 0; i < 1000; i++ {
		_ = esp.SYSTEM.CPU_PER_CONF.Get()
	}
	esp.SYSTEM.SetCPU_PER_CONF_CPUPERIOD_SEL(2)
	for i := 0; i < 1000; i++ {
		_ = esp.SYSTEM.CPU_PER_CONF.Get()
	}
	esp.SYSTEM.SetCPU_PER_CONF_CPU_WAIT_MODE_FORCE_ON(0)
}

// InitPlatform0 starts PSRAM and configures timers and interrupts.
// Must be called from the board's runtime.platformInit0 before heap init.
//
//go:noheap
func InitPlatform0() {
	startPSRAM()
	initTimer()
	interruptInit()
	initTimerInterruptESP32S3()
}

func initTimerInterruptESP32S3() {
	esp.TIMG0.INT_CLR.Set(esp.TIMG_INT_CLR_T0)
	esp.INTERRUPT_CORE0.CORE_0_INTR_MAP[esp.IRQ_TG0_T0_LEVEL].Set(timerAlarmCPUInterrupt)
	timerAlarmInterrupt = interrupt.New(timerAlarmCPUInterrupt, timerAlarmHandler)
	_ = timerAlarmInterrupt.Enable()
}

// Called from the default espradio_user_exception in target/espressif/esp32s3/esp32s3-interrupts.S.
//
//export handleException
func handleException(cause uint32, epc, excvaddr uintptr) {
	println("*** Exception:     pc:", epc)
	println("*** Exception:  cause:", cause)
	println("*** Exception:  vaddr:", excvaddr)
}
