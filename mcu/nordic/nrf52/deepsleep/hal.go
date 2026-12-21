//go:build soc.nrf52832 || soc.nrf52833 || soc.nrf52840

package deepsleep

import (
	"time"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/mcu/nordic/nrf52"
)

type halDeepSleep struct {
	wakePin nrf52.Pin
}

func (halDeepSleep) WakeAfter(d time.Duration) error { return WakeAfter(d) }
func (h halDeepSleep) WakeOnPin(level bool) error    { return WakeOnPin(h.wakePin, level) }
func (halDeepSleep) Sleep() error                    { return Sleep() }
func (halDeepSleep) ReadRetained(i int) uint32       { return ReadRetained(i) }
func (halDeepSleep) WriteRetained(i int, v uint32)   { WriteRetained(i, v) }

// HAL returns the chip-agnostic hal.DeepSleep adapter using wakePin for WakeOnPin.
func HAL(wakePin nrf52.Pin) hal.DeepSleep { return halDeepSleep{wakePin: wakePin} }
