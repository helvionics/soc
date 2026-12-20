//go:build soc.rp2040 || soc.rp2350

package rp2

import (
	"runtime/interrupt"

	rp "github.com/helvionics/soc/mcu/raspberrypi/rp2/reg"
)

// Reset everything apart from ROSC and XOSC. PROC1 is the top bit.
const watchdogResetMask = (rp.PSM_WDSEL_PROC1<<1 - 1) &^ (rp.PSM_WDSEL_ROSC | rp.PSM_WDSEL_XOSC)

// CPUReset performs a hard system reset using the watchdog.
//
// SYSRESETREQ resets only the processors and leaves USB in a bad state.
// This follows watchdog_reboot in pico-sdk hardware_watchdog/watchdog.c.
func CPUReset() {
	interrupt.Disable()
	rp.WATCHDOG.CTRL.ClearBits(rp.WATCHDOG_CTRL_ENABLE)

	rp.PSM.WDSEL.Set(watchdogResetMask)

	// Clear the bootrom watchdog boot magic so it does a normal boot.
	rp.WATCHDOG.SCRATCH4.Set(0)

	rp.WATCHDOG.CTRL.SetBits(rp.WATCHDOG_CTRL_TRIGGER)
	for {
	}
}
