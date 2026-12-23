//go:build soc.esp32 || soc.esp32s3 || soc.esp32c3 || soc.esp32c5 || soc.esp32c6 || soc.esp32p4

package esp32

import "go.helvionics.tech/soc/hal"

// HALFlash returns the chip-agnostic hal.BlockDevice for on-chip flash.
func HALFlash() hal.BlockDevice { return Flash }

// HALGetRNG returns a 32-bit hardware random number.
func HALGetRNG() (uint32, error) { return GetRNG() }
