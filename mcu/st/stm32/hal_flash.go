//go:build soc.stm32f4 || soc.stm32l4 || soc.stm32wlx

package stm32

import "go.helvionics.tech/soc/hal"

// HALFlash returns the on-chip flash block device.
func HALFlash() hal.BlockDevice { return Flash }
