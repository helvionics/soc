//go:build soc.stm32 && !soc.stm32wlx

package deepsleep

import (
	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/mcu/st/stm32"
)

// HAL returns nil on STM32 chips without a ported deep sleep driver.
func HAL(wakePin stm32.Pin) hal.DeepSleep { return nil }
