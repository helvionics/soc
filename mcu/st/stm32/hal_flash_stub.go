//go:build soc.stm32 && !(soc.stm32f4 || soc.stm32l4 || soc.stm32wlx)

package stm32

import "github.com/helvionics/soc/hal"

// HALFlash returns nil on STM32 chips without a ported flash driver.
func HALFlash() hal.BlockDevice { return nil }

// FlashDataStart returns 0 on STM32 chips without a ported flash driver.
func FlashDataStart() uintptr { return 0 }

// FlashDataEnd returns 0 on STM32 chips without a ported flash driver.
func FlashDataEnd() uintptr { return 0 }
