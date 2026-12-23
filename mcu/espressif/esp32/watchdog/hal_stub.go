//go:build soc.esp32h2

package watchdog

import "go.helvionics.tech/soc/hal"

// HAL returns nil on chips without a ported watchdog driver.
func HAL() hal.Watchdog { return nil }
