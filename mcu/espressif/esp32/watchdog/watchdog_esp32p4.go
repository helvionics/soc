//go:build soc.esp32p4

package watchdog

import esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"

// Config writes reach the watchdog clock domain only after this bit is set.
const wdtConfUpdate = esp.TIMG_WDTCONFIG0_WDT_CONF_UPDATE_EN

// MWDT1 uses the 40 MHz XTAL, clock select 0.
const wdtClockMHz = 40

func wdtClockInit() {
	esp.HP_SYS_CLKRST.SetSOC_CLK_CTRL2_TIMERGRP1_APB_CLK_EN(1)
	esp.HP_SYS_CLKRST.SetHP_RST_EN1_RST_EN_TIMERGRP1(0)
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL21_TIMERGRP1_WDT_SRC_SEL(0)
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL21_TIMERGRP1_WDT_CLK_EN(1)
}
