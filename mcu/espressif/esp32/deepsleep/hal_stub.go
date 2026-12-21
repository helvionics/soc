//go:build soc.esp32h2 || soc.esp32p4

package deepsleep

import (
	"go.helvionics.tech/soc/mcu/espressif/esp32"
	"go.helvionics.tech/soc/hal"
)

// HAL returns nil on chips without a ported deep sleep driver.
func HAL(wakePin esp32.Pin) hal.DeepSleep { return nil }
