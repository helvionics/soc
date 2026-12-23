//go:build soc.sam

package sam

import (
	"device/arm"
	"errors"
	_ "unsafe"

	"go.helvionics.tech/soc/hal"
)

var errNotSupported = errors.New("sam: not supported on this chip")

// PSRAM returns nil on SAMD21/SAMD51.
func PSRAM() []byte { return nil }

// CPUReset performs a Cortex-M system reset.
func CPUReset() { arm.SystemReset() }

// HALDeepSleep returns nil (no upstream deep sleep driver for SAMD).
func HALDeepSleep() hal.DeepSleep { return nil }

// InitPlatform0 initializes SAMD clocks and RTC.
// Must be called from the board's runtime.platformInit0 before heap init.
//
//go:noheap
func InitPlatform0() {
	initPlatformChip()
}

//go:linkname platformTickNS runtime.platformTickNS
func platformTickNS() uint64 { return 1 }

//go:linkname platformTicks runtime.platformTicks
func platformTicks() uint64 {
	return rawRTCTicks() * 1953125 / 64
}

//go:linkname platformSleep runtime.platformSleep
func platformSleep(ns uint64) {
	d := (ns/1953125)*64 + ((ns%1953125)*64)/1953125
	if d == 0 {
		return
	}
	sleepRTCTicks(d)
}
