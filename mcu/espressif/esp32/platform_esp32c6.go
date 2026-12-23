//go:build soc.esp32c6

package esp32

import (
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
	esp.TIMG0.WDTWPROTECT.Set(0x50D83AA1)
	esp.TIMG0.WDTCONFIG0.Set(0)
	esp.TIMG1.WDTWPROTECT.Set(0x50D83AA1)
	esp.TIMG1.WDTCONFIG0.Set(0)
	esp.LP_WDT.WDTWPROTECT.Set(0x50D83AA1)
	esp.LP_WDT.WDTCONFIG0.Set(0)
	esp.LP_WDT.SWD_WPROTECT.Set(0x50D83AA1)
	esp.LP_WDT.SWD_CONF.SetBits(esp.LP_WDT_SWD_CONF_SWD_DISABLE)

	esp.HP_APM.FUNC_CTRL.Set(0)
	esp.LP_APM.FUNC_CTRL.Set(0)
	esp.LP_APM0.FUNC_CTRL.Set(0)

	esp.PCR.CPU_FREQ_CONF.Set(0 << 8)
	esp.PCR.AHB_FREQ_CONF.Set(3 << 8)
	esp.PCR.APB_FREQ_CONF.Set(0 << 8)
	esp.PCR.SYSCLK_CONF.Set(1<<16 | 2<<8)
}

// InitPlatform0 configures interrupts and timers.
// Must be called from the board's runtime.platformInit0 before heap init.
//
//go:noheap
func InitPlatform0() {
	esp.PCR.TIMERGROUP[0].SetCONF_CLK_EN(1)
	esp.PCR.TIMERGROUP[0].SetTIMER_CLK_CONF_TIMER_CLK_SEL(1)
	esp.PCR.TIMERGROUP[0].SetTIMER_CLK_CONF_TIMER_CLK_EN(1)

	interruptInit()
	initTimer()
	initTimerInterrupt()
}
