//go:build soc.nrf52832 || soc.nrf52833 || soc.nrf52840

// Package deepsleep powers the chip down until a timer or pin wakes it.
package deepsleep

import (
	"errors"
	"time"

	"github.com/helvionics/soc/mcu/nordic/nrf52"
)

var (
	ErrDuration = errors.New("deepsleep: duration out of range")
	ErrTimer    = errors.New("deepsleep: timer wake not supported")
	ErrPin      = errors.New("deepsleep: pin cannot wake the chip")
)

var (
	_ func(time.Duration) error    = WakeAfter
	_ func(nrf52.Pin, bool) error  = WakeOnPin
	_ func() error                 = Sleep
	_ func(int) uint32             = ReadRetained
	_ func(int, uint32)            = WriteRetained
)
