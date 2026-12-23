//go:build soc.mimxrt1062

package imxrt

import (
	"device/arm"
	"errors"
	"runtime"
	"unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/hal/console"
)

var errNotSupported = errors.New("imxrt: not supported on this chip")

const hasScheduler = console.HasScheduler

func gosched() { runtime.Gosched() }

func HALFlash() hal.BlockDevice   { return Flash }
func HALGetRNG() (uint32, error)  { return 0, errNotSupported }
func CPUReset()                   { arm.SystemReset() }
func HALWatchdog() hal.Watchdog   { return nil }
func HALDeepSleep() hal.DeepSleep { return nil }
func PSRAM() []byte               { return nil }

//go:linkname platformPreinit runtime.platformPreinit
//go:noheap
func platformPreinit() {
	arm.DisableInterrupts()
	initSystem()
	initClocks()
}

//go:extern _sramfuncs
var _sramfuncs [0]byte

//go:extern _eramfuncs
var _eramfuncs [0]byte

//go:extern _framfuncs
var _framfuncs [0]byte

// initRamFuncs copies the .ramfuncs section to its OCRAM run address.
// See machine_mimxrt1062_flash.go for the functions in this section.
//
//go:noheap
func initRamFuncs() {
	src := uintptr(unsafe.Pointer(&_framfuncs))
	dst := uintptr(unsafe.Pointer(&_sramfuncs))
	length := uintptr(unsafe.Pointer(&_eramfuncs)) - dst
	for i := uintptr(0); i < length; i += 4 {
		*(*uint32)(unsafe.Pointer(dst + i)) = *(*uint32)(unsafe.Pointer(src + i))
	}
}

// InitPlatform0 copies .ramfuncs and initializes caches and peripherals after preinit (.data/.bss).
// Must be called from the board's runtime.platformInit0 before heap init.
//
//go:noheap
func InitPlatform0() {
	initRamFuncs()
	initCache()
	initPeripherals()
	arm.EnableInterrupts(0)
}
