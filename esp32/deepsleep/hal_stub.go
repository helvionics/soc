//go:build soc.esp32h2 || soc.esp32p4

package deepsleep

import "github.com/helvionics/soc/hal"

// HAL returns nil on chips without a ported deep sleep driver.
func HAL() hal.DeepSleep { return nil }
