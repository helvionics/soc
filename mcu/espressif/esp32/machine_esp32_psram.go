//go:build soc.esp32 && soc.psram

package esp32

import (
	"errors"
	"runtime/volatile"
)

var errPinUsedByPSRAM = errors.New("machine: pin is used by PSRAM")

// psramPin reports whether p is a PSRAM data, clock or select pin while PSRAM
// is on. The pins depend on the chip package, see psram_esp32.go.
func psramPin(p Pin) bool {
	// not PSRAM(), which is also nil when .psram uses all of it
	return volatile.LoadUint8(&psramReady) != 0 && psramPinUsed(uint32(p))
}
