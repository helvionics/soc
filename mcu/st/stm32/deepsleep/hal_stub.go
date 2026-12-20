//go:build soc.stm32 && !soc.stm32wlx

package deepsleep

import (
	"github.com/helvionics/soc/hal"
	"github.com/helvionics/soc/mcu/st/stm32"
)

// HAL returns nil on STM32 chips without a ported deep sleep driver.
func HAL(wakePin stm32.Pin) hal.DeepSleep { return nil }
