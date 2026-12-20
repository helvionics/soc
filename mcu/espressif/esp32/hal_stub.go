//go:build soc.esp32h2 || soc.esp32p4

package esp32

import (
	"errors"

	"github.com/helvionics/soc/hal"
)

var errNotSupported = errors.New("esp32: not supported on this chip")

// HALFlash returns nil on chips without a ported flash driver.
func HALFlash() hal.BlockDevice { return nil }

// FlashDataStart returns 0 on chips without a ported flash driver.
func FlashDataStart() uintptr { return 0 }

// FlashDataEnd returns 0 on chips without a ported flash driver.
func FlashDataEnd() uintptr { return 0 }

// HALGetRNG returns an error on chips without a ported RNG driver.
func HALGetRNG() (uint32, error) { return 0, errNotSupported }

// ResetReason returns ResetUnknown on chips without a ported reset driver.
func ResetReason() ResetCause { return ResetUnknown }

// ResetReasonRaw returns 0 on chips without a ported reset driver.
func ResetReasonRaw() uint32 { return 0 }

// CPUReset is a no-op on chips without a ported reset driver.
func CPUReset() {}
