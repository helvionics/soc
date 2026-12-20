//go:build soc.rp2040 || soc.rp2350

package rp2

import (
	"runtime/volatile"

	"github.com/helvionics/soc/hal"
	"github.com/helvionics/soc/internal/console"
)

// Console is the serial console interface backed by USB, UART, or a no-op sink.
type Console = hal.Console

// Serial is the active console selected by -serial={usb,uart,none}.
// Must remain zero-initialized so initAll() does not overwrite InitConsole() writes.
var Serial Console

// DefaultSerial returns the active console, or a no-op sink if uninitialized.
func DefaultSerial() Console {
	if Serial != nil {
		return Serial
	}
	return console.Null{}
}

var consoleReady volatile.Register32

func consoleYield() { console.Yield() }
