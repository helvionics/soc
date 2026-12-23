//go:build soc.esp32p4

package rmt

import (
	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
	"runtime/interrupt"
)

// RMT RAM base: RMT (0x500a2000) + 0x800.
const memBase = 0x500a2800

// XTAL clock (40 MHz), RMT_CLK_SRC_SEL = 0.
const clockFreq = 40_000_000

const (
	cpuInterruptFromRMT = 16
	intrMap             = cpuInterruptFromRMT + esp.CLICExtIntrNumOffset
)

// RMT_SIG_OUT0..3 GPIO matrix signal indices on ESP32-P4.
var signalOut = [...]uint32{246, 247, 248, 249}

var (
	Channel0 = &Channel{ch: 0}
	Channel1 = &Channel{ch: 1}
	Channel2 = &Channel{ch: 2}
	Channel3 = &Channel{ch: 3}
)

var channels = [...]*Channel{Channel0, Channel1, Channel2, Channel3}

func enableClock() {
	esp.HP_SYS_CLKRST.SetSOC_CLK_CTRL2_RMT_SYS_CLK_EN(1)
	esp.HP_SYS_CLKRST.SetHP_RST_EN1_RST_EN_RMT(1)
	esp.HP_SYS_CLKRST.SetHP_RST_EN1_RST_EN_RMT(0)
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL22_RMT_CLK_SRC_SEL(0) // XTAL (40 MHz)
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL22_RMT_CLK_DIV_NUM(0)
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL22_RMT_CLK_DIV_NUMERATOR(0)
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL22_RMT_CLK_DIV_DENOMINATOR(0)
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL22_RMT_CLK_EN(1)
	esp.RMT.SetSYS_CONF_SCLK_DIV_NUM(0)
	esp.RMT.SetSYS_CONF_SCLK_DIV_A(0)
	esp.RMT.SetSYS_CONF_SCLK_DIV_B(1)
	esp.RMT.SetSYS_CONF_SCLK_SEL(1)
	esp.RMT.SetSYS_CONF_SCLK_ACTIVE(1)
}

func enableInterrupt() {
	esp.INTERRUPT_CORE0.CORE_0_INTR_MAP[esp.IRQ_RMT].Set(intrMap)
	interrupt.New(cpuInterruptFromRMT, func(interrupt.Interrupt) {
		handleInterrupt()
	}).Enable()
}
