//go:build soc.esp32h2

package esp32

import (
	_ "unsafe"

	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

const (
	timerDivider = 4
	nsPerTick    = 125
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

	esp.PCR.SetCPU_FREQ_CONF_CPU_DIV_NUM(0)
	esp.PCR.SetAHB_FREQ_CONF_AHB_DIV_NUM(0)
	esp.PCR.SetAPB_FREQ_CONF_APB_DIV_NUM(0)
	esp.PCR.SetSYSCLK_CONF_SOC_CLK_SEL(0)
	esp.PCR.SetBUS_CLK_UPDATE_BUS_CLOCK_UPDATE(1)
	for esp.PCR.GetBUS_CLK_UPDATE_BUS_CLOCK_UPDATE() != 0 {
	}
}

// InitPlatform0 configures interrupts and timers.
// Must be called from the board's runtime.platformInit0 before heap init.
//
//go:noheap
func InitPlatform0() {
	esp.PCR.TIMERGROUP[0].SetCONF_CLK_EN(1)
	esp.PCR.TIMERGROUP[0].SetTIMER_CLK_CONF_TIMER_CLK_SEL(0)
	esp.PCR.TIMERGROUP[0].SetTIMER_CLK_CONF_TIMER_CLK_EN(1)

	interruptInit()
	initTimer()
	initTimerInterrupt()
}
