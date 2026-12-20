//go:build soc.esp32 || soc.esp32s3 || soc.esp32c3 || soc.esp32c5 || soc.esp32c6

package deepsleep

import (
	"time"

	"github.com/helvionics/soc/hal"
)

type halDeepSleep struct{}

func (halDeepSleep) WakeAfter(d time.Duration) error { return WakeAfter(d) }
func (halDeepSleep) Sleep() error                    { return Sleep() }
func (halDeepSleep) ReadRetained(i int) uint32       { return ReadRetained(i) }
func (halDeepSleep) WriteRetained(i int, v uint32)   { WriteRetained(i, v) }

// HAL returns the chip-agnostic hal.DeepSleep adapter.
func HAL() hal.DeepSleep { return halDeepSleep{} }
