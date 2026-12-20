//go:build soc.rp2040 || soc.rp2350

// Package deepsleep powers the chip down until a timer or a pin wakes it.
package deepsleep

import (
	"errors"
	"time"

	"github.com/helvionics/soc/mcu/raspberrypi/rp2"
)

var (
	ErrTimer    = errors.New("deepsleep: timer wake not supported")
	ErrPin      = errors.New("deepsleep: pin cannot wake the chip")
	ErrDuration = errors.New("deepsleep: negative duration")
)

var (
	_ func(time.Duration) error = WakeAfter
	_ func(rp2.Pin, bool) error = WakeOnPin
	_ func() error              = Sleep
	_ func(int) uint32          = ReadRetained
	_ func(int, uint32)         = WriteRetained
)

const _ = RetainedCount
