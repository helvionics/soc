//go:build soc.rp2040 || soc.rp2350

package watchdog

import (
	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/mcu/raspberrypi/rp2"
)

// HAL returns the chip-agnostic hal.Watchdog adapter for RP2.
func HAL() hal.Watchdog { return rp2.HALWatchdog() }
