//go:build soc.nrf52832

package watchdog

import "github.com/helvionics/soc/hal"

// HAL returns nil on nRF52832 (no upstream watchdog driver).
func HAL() hal.Watchdog { return nil }
