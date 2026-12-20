//go:build soc.stm32wlx

package deepsleep

import (
	"errors"
	"time"

	"github.com/helvionics/soc/mcu/st/stm32"
)

var (
	ErrDuration = errors.New("deepsleep: duration out of range")
	ErrTimer    = errors.New("deepsleep: timer wake not supported")
	ErrPin      = errors.New("deepsleep: pin cannot wake the chip")
)

var (
	_ func(time.Duration) error   = WakeAfter
	_ func(stm32.Pin, bool) error = WakeOnPin
	_ func() error                = Sleep
	_ func(int) uint32            = ReadRetained
	_ func(int, uint32)           = WriteRetained
)

// durationTicks converts d to ticks of a clock at hz without overflow.
func durationTicks(d time.Duration, hz uint64) uint64 {
	us := uint64(d / time.Microsecond)
	return us/1_000_000*hz + us%1_000_000*hz/1_000_000
}
