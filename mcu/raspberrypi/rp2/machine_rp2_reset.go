//go:build soc.rp2040 || soc.rp2350

package rp2

import rp "github.com/helvionics/soc/mcu/raspberrypi/rp2/reg"

// ResetReason returns why the chip last reset.
func ResetReason() ResetCause {
	raw := ResetReasonRaw()
	switch {
	case raw&resetDeepSleepFlag != 0:
		return ResetDeepSleep
	case raw&rp.WATCHDOG_REASON_FORCE != 0:
		return ResetSoftware
	case raw&rp.WATCHDOG_REASON_TIMER != 0:
		return ResetWatchdog
	default:
		return chipResetCause(raw)
	}
}
