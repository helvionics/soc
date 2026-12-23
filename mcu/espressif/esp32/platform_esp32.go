//go:build soc.esp32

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
	esp.RTC_CNTL.WDTWPROTECT.Set(0x050D83AA1)
	esp.RTC_CNTL.WDTCONFIG0.Set(0)
	esp.TIMG0.WDTWPROTECT.Set(0x50D83AA1)
	esp.TIMG0.WDTCONFIG0.Set(0)

	esp.RTC_CNTL.CLK_CONF.Set((1 << esp.RTC_CNTL_CLK_CONF_SOC_CLK_SEL_Pos) |
		(2 << esp.RTC_CNTL_CLK_CONF_CK8M_DIV_SEL_Pos) |
		(1 << esp.RTC_CNTL_CLK_CONF_DIG_CLK8M_D256_EN_Pos) |
		(1 << esp.RTC_CNTL_CLK_CONF_CK8M_DIV_Pos))
	esp.DPORT.CPU_PER_CONF.Set(1)
}

// InitPlatform0 starts PSRAM and configures timers and interrupts.
// Must be called from the board's runtime.platformInit0 before heap init.
//
//go:noheap
func InitPlatform0() {
	startPSRAM()
	initTimer()
	interruptInit()
	initTimerInterruptESP32()
}

// FlushSerial is a no-op on ESP32 (UART console has no USB FIFO to flush).
func FlushSerial() {}

func initTimerInterruptESP32() {
	esp.TIMG0.INT_CLR.Set(esp.TIMG_INT_CLR_T0)
	esp.DPORT.CORE_0_INTR_MAP[esp.IRQ_TG0_T0_LEVEL].Set(timerAlarmCPUInterrupt)
	timerAlarmInterrupt = interrupt.New(timerAlarmCPUInterrupt, timerAlarmHandler)
	_ = timerAlarmInterrupt.Enable()
}
