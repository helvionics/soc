//go:build soc.avr

package avr

import (
	devavr "device/avr"
	"errors"
	"runtime/interrupt"
	"runtime/volatile"
	"unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/internal/console"
	avr "go.helvionics.tech/soc/mcu/microchip/avr/reg"
)

var errNotSupported = errors.New("avr: not supported on this chip")

func HALFlash() hal.BlockDevice   { return nil }
func FlashDataStart() uintptr     { return 0 }
func FlashDataEnd() uintptr       { return 0 }
func HALGetRNG() (uint32, error)  { return 0, errNotSupported }
func ResetReason() hal.ResetCause { return hal.ResetUnknown }
func ResetReasonRaw() uint32      { return 0 }
func CPUReset()                   {}
func HALWatchdog() hal.Watchdog   { return nil }
func HALDeepSleep() hal.DeepSleep { return nil }
func PSRAM() []byte               { return nil }
func InitUSB()                    {}

func boardInit0()
func boardInit1()

//go:linkname platformInit0 runtime.platformInit0
//go:noheap
func platformInit0() {
	boardInit0()
	initMonotonicTimer()
	devavr.SEI()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	boardInit1()
}

var (
	ticksCount        uint64
	nanosecondsInTick uint64
)

//go:noheap
func initMonotonicTimer() {
	ticksCount = 0
	nanosecondsInTick = 256 * 1e9 / uint64(CPUFrequency())

	interrupt.New(avr.IRQ_TIMER0_OVF, handleTimer0OVF).Enable()

	avr.TIMSK0.ClearBits(avr.TIMSK0_TOIE0 | avr.TIMSK0_OCIE0A | avr.TIMSK0_OCIE0B)
	avr.TCNT0.Set(0)
	avr.OCR0A.Set(0xff)
	avr.TCCR0A.Set(avr.TCCR0A_WGM00 | avr.TCCR0A_WGM01)
	avr.TCCR0B.Set(avr.TCCR0B_CS00)
	avr.TIMSK0.SetBits(avr.TIMSK0_TOIE0)
}

func handleTimer0OVF(i interrupt.Interrupt) {
	ticks := volatile.LoadUint64(&ticksCount)
	ticks += nanosecondsInTick
	volatile.StoreUint64(&ticksCount, ticks)
}

func adjustMonotonicTimer() {
	mask := interrupt.Disable()
	nanosecondsInTick = currentNanosecondsInTick()
	interrupt.Restore(mask)
}

func currentNanosecondsInTick() uint64 {
	tccr0b := avr.TCCR0B.Get()
	var prescaler uint64
	switch tccr0b & 0x7 {
	case 1:
		prescaler = 1
	case 2:
		prescaler = 8
	case 3:
		prescaler = 64
	case 4:
		prescaler = 256
	case 5:
		prescaler = 1024
	default:
		return 0
	}

	// WGM0[1:0] are bits 1:0 of TCCR0A; WGM02 is bit 3 of TCCR0B.
	mode := (avr.TCCR0A.Get() & 0x3) | ((tccr0b & 0x8) >> 1)
	var counts uint64
	switch mode {
	case 0, 3:
		counts = 256
	case 1:
		counts = 510
	case 7:
		counts = uint64(avr.OCR0A.Get()) + 1
	case 5:
		counts = uint64(avr.OCR0A.Get()) * 2
	default:
		counts = 1
	}

	return counts * prescaler * 1e9 / uint64(CPUFrequency())
}

//go:linkname platformTickNS runtime.platformTickNS
func platformTickNS() uint64 { return 1 }

//go:linkname platformTicks runtime.platformTicks
func platformTicks() uint64 {
	state := interrupt.Disable()
	t := volatile.LoadUint64((*uint64)(unsafe.Pointer(&ticksCount)))
	interrupt.Restore(state)
	return t
}

//go:linkname platformSleep runtime.platformSleep
func platformSleep(d uint64) {
	waitTill := platformTicks() + d
	for {
		devavr.Sleep()
		if waitTill <= platformTicks() {
			return
		}
		if console.HasScheduler {
			return
		}
	}
}
