//go:build soc.esp32 || soc.esp32s3 || soc.esp32c3 || soc.esp32c5 || soc.esp32c6

package esp32

import "github.com/helvionics/soc/hal"

// HALFlash returns the chip-agnostic hal.BlockDevice for on-chip flash.
func HALFlash() hal.BlockDevice { return Flash }

// HALGetRNG returns a 32-bit hardware random number.
func HALGetRNG() (uint32, error) { return GetRNG() }

// PSRAM returns nil when external PSRAM is not initialized on this target.
func PSRAM() []byte { return nil }
