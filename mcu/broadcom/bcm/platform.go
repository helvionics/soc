//go:build soc.bcm

package bcm

import (
	"errors"
	"runtime/volatile"
	"unsafe"

	"go.helvionics.tech/soc/hal"
	reg "go.helvionics.tech/soc/mcu/broadcom/bcm/reg"
)

var errNotSupported = errors.New("bcm: not supported on this chip")

// The system timer is a free running 64-bit counter at 1 MHz.
// BCM2835 ARM Peripherals, chapter 12.
var (
	timerCLO = (*volatile.Register32)(unsafe.Pointer(uintptr(reg.PeripheralBase + 0x3004)))
	timerCHI = (*volatile.Register32)(unsafe.Pointer(uintptr(reg.PeripheralBase + 0x3008)))
)

//go:linkname platformTickNS runtime.platformTickNS
func platformTickNS() uint64 { return 1000 }

//go:linkname platformTicks runtime.platformTicks
func platformTicks() uint64 {
	for {
		hi := timerCHI.Get()
		lo := timerCLO.Get()
		if timerCHI.Get() == hi {
			return uint64(hi)<<32 | uint64(lo)
		}
	}
}

//go:linkname platformSleep runtime.platformSleep
func platformSleep(d uint64) {
	end := platformTicks() + d
	for platformTicks() < end {
	}
}

//export bcm283x_return_to_uboot
func returnToUBoot(code int)

//go:linkname platformExit runtime.platformExit
func platformExit(code int) {
	returnToUBoot(code)
}

// InitPlatform0 performs pre-heap BCM initialization (no-op; U-Boot initializes clocks).
//
//go:noheap
func InitPlatform0() {}

func HALFlash() hal.BlockDevice       { return nil }
func FlashDataStart() uintptr         { return 0 }
func FlashDataEnd() uintptr           { return 0 }
func HALGetRNG() (uint32, error)      { return 0, errNotSupported }
func ResetReason() hal.ResetCause     { return hal.ResetUnknown }
func ResetReasonRaw() uint32          { return 0 }
func CPUReset()                       { returnToUBoot(0) }
func HALWatchdog() hal.Watchdog       { return nil }
func HALDeepSleep() hal.DeepSleep     { return nil }
func PSRAM() []byte                   { return nil }
func InitUSB()                        {}
func HALDefaultI2C() (hal.I2C, error) { return nil, errNotSupported }

type crlfConsole struct {
	hal.Console
}

func (c crlfConsole) WriteByte(b byte) error {
	if b == '\n' {
		_ = c.Console.WriteByte('\r')
	}
	return c.Console.WriteByte(b)
}

func (c crlfConsole) Write(p []byte) (int, error) {
	for i, b := range p {
		if err := c.WriteByte(b); err != nil {
			return i, err
		}
	}
	return len(p), nil
}

// CRLFConsole wraps a hal.Console so '\n' emits "\r\n", matching U-Boot serial
// console expectations on Raspberry Pi boards.
func CRLFConsole(c hal.Console) hal.Console {
	return crlfConsole{Console: c}
}
