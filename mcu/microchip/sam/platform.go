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

func boardInit0()
func boardInit1()

//go:linkname platformInit0 runtime.platformInit0
//go:noheap
func platformInit0() {
	boardInit0()
	initPlatformChip()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	boardInit1()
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
		d = 1
	}
	sleepRTCTicks(d)
}
