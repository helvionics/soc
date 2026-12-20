//go:build soc.rp2040 || soc.rp2350

package watchdog

import (
	"github.com/helvionics/soc/hal"
	"github.com/helvionics/soc/mcu/raspberrypi/rp2"
)

// HAL returns the chip-agnostic hal.Watchdog adapter for RP2.
func HAL() hal.Watchdog { return rp2.HALWatchdog() }
