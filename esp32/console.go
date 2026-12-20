//go:build soc.esp32 || soc.esp32s3 || soc.esp32c3 || soc.esp32c5 || soc.esp32c6 || soc.esp32h2 || soc.esp32p4

package esp32

import (
	"errors"
	"runtime/volatile"

	"github.com/helvionics/soc/hal"
)

// Console is the serial console interface backed by USB Serial/JTAG, USB OTG,
// UART0, or a no-op sink depending on the -serial={usb,uart,none} build flag.
type Console = hal.Console

// Serial is the active console selected by -serial={usb,uart,none}.
// Must remain zero-initialized so initAll() does not overwrite InitConsole() writes.
var Serial Console

// DefaultSerial returns the active console, or a no-op sink if uninitialized.
func DefaultSerial() Console {
	if Serial != nil {
		return Serial
	}
	return nullConsole{}
}

var consoleReady volatile.Register32

var errConsoleDisabled = errors.New("esp32: console disabled")

type nullConsole struct{}

func (nullConsole) WriteByte(byte) error        { return nil }
func (nullConsole) Write(p []byte) (int, error) { return len(p), nil }
func (nullConsole) ReadByte() (byte, error)     { return 0, errConsoleDisabled }
func (nullConsole) Buffered() int               { return 0 }
