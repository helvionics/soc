// Package console provides the chip-agnostic runtime console binder,
// null console fallback, and scheduler-aware yield helpers for board packages.
package console

import (
	"errors"
	"runtime/volatile"

	"go.helvionics.tech/soc/hal"
)

// ErrDisabled is returned by Null.ReadByte when the console is disabled or uninitialized.
var ErrDisabled = errors.New("console: disabled")

// Null is a no-op hal.Console sink used when -serial=none or before Set runs.
type Null struct{}

func (Null) WriteByte(byte) error        { return nil }
func (Null) Write(p []byte) (int, error) { return len(p), nil }
func (Null) ReadByte() (byte, error)     { return 0, ErrDisabled }
func (Null) Buffered() int               { return 0 }

var (
	active hal.Console
	ready  volatile.Register32
)

// Set registers the board's active console device (typically called from
// platformInit1). Passing nil disables console output.
func Set(c hal.Console) {
	if c == nil {
		ready.Set(0)
		active = nil
		return
	}
	active = c
	ready.Set(1)
}

// Get returns the registered console device, or Null{} if none is configured.
func Get() hal.Console {
	if ready.Get() == 0 {
		return Null{}
	}
	return active
}
