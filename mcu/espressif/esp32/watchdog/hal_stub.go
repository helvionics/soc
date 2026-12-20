//go:build soc.esp32h2 || soc.esp32p4

package watchdog

import "github.com/helvionics/soc/hal"

// HAL returns nil on chips without a ported watchdog driver.
func HAL() hal.Watchdog { return nil }
