// Package console provides shared console fallback and scheduler-aware yield helpers
// for out-of-tree SoC packages.
package console

import "errors"

// ErrDisabled is returned by Null.ReadByte when the console is disabled or uninitialized.
var ErrDisabled = errors.New("console: disabled")

// Null is a no-op hal.Console sink used when -serial=none or before InitConsole runs.
type Null struct{}

func (Null) WriteByte(byte) error        { return nil }
func (Null) Write(p []byte) (int, error) { return len(p), nil }
func (Null) ReadByte() (byte, error)     { return 0, ErrDisabled }
func (Null) Buffered() int               { return 0 }
