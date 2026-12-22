//go:build soc.mimxrt1062

package imxrt

import (
	"device/arm"
	"errors"
	"runtime"
	_ "unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/hal/console"
)

var errNotSupported = errors.New("imxrt: not supported on this chip")

const hasScheduler = console.HasScheduler

func gosched() { runtime.Gosched() }

func HALFlash() hal.BlockDevice  { return nil }
func FlashDataStart() uintptr    { return 0 }
func FlashDataEnd() uintptr      { return 0 }
func HALGetRNG() (uint32, error) { return 0, errNotSupported }
func CPUReset()                  { arm.SystemReset() }
func HALWatchdog() hal.Watchdog  { return nil }
func HALDeepSleep() hal.DeepSleep { return nil }
func PSRAM() []byte              { return nil }

// InitPlatform0 initializes system, clocks, caches, and peripherals.
// Must be called from the board's runtime.platformInit0 before heap init.
//
//go:noheap
func InitPlatform0() {
	irq := arm.DisableInterrupts()
	initSystem()
	initClocks()
	initCache()
	initPeripherals()
	arm.EnableInterrupts(irq)
}
