//go:build soc.esp32h2 || soc.esp32p4

package esp32

import (
	"errors"

	"github.com/helvionics/soc/hal"
)

var errNotSupported = errors.New("esp32: not supported on this chip")

// HALFlash returns nil on chips without a ported flash driver.
func HALFlash() hal.BlockDevice { return nil }

// HALGetRNG returns an error on chips without a ported RNG driver.
func HALGetRNG() (uint32, error) { return 0, errNotSupported }

// PSRAM returns nil when external PSRAM is not initialized on this target.
func PSRAM() []byte { return nil }
