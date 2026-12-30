//go:build soc.avr

package avr

import (
	devavr "device/avr"
	"errors"
	"runtime/interrupt"
	"runtime/volatile"
	"unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/hal/console"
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

// InitPlatform0 initializes the AVR monotonic timer and enables global interrupts.
// Must be called from the board's runtime.platformInit0 before heap init.
//
//go:noheap
func InitPlatform0() {
	initMonotonicTimer()
	devavr.SEI()
}

var (
	ticksCount         uint64
	nanosecondsInTick  uint64
	nanosecondsInCount uint32
)

//go:noheap
func initMonotonicTimer() {
	ticksCount = 0
	// Timer0 counts every 64 CPU cycles and overflows every 256 counts.
	nanosecondsInTick = 256 * 64 * 1e9 / uint64(CPUFrequency())
	// nanosecondsInCount is 0 unless Timer0 is in fast PWM mode 3.
	nanosecondsInCount = uint32(64 * 1e9 / uint64(CPUFrequency()))

	interrupt.New(avr.IRQ_TIMER0_OVF, handleTimer0OVF).Enable()

	avr.TIMSK0.ClearBits(avr.TIMSK0_TOIE0 | avr.TIMSK0_OCIE0A | avr.TIMSK0_OCIE0B)
	avr.TCNT0.Set(0)
	avr.OCR0A.Set(0xff)
	avr.TCCR0A.Set(avr.TCCR0A_WGM00 | avr.TCCR0A_WGM01)
	avr.TCCR0B.Set(avr.TCCR0B_CS00 | avr.TCCR0B_CS01)
	avr.TIMSK0.SetBits(avr.TIMSK0_TOIE0)
}

func handleTimer0OVF(i interrupt.Interrupt) {
	ticks := volatile.LoadUint64(&ticksCount)
	ticks += nanosecondsInTick
	volatile.StoreUint64(&ticksCount, ticks)
}

// pauseMonotonicTimer saves the time in ticksCount before PWM changes the Timer0 rate.
// Call it with interrupts disabled, and call adjustMonotonicTimer after the change.
func pauseMonotonicTimer() {
	ticksCount = platformTicks()
	avr.TCNT0.Set(0)
	avr.TIFR0.Set(avr.TIFR0_TOV0)
}

func adjustMonotonicTimer() {
	mask := interrupt.Disable()
	nanosecondsInTick = currentNanosecondsInTick()
	nanosecondsInCount = 0
	const fastPWM = avr.TCCR0A_WGM00 | avr.TCCR0A_WGM01
	if avr.TCCR0A.Get()&fastPWM == fastPWM && !avr.TCCR0B.HasBits(avr.TCCR0B_WGM02) {
		nanosecondsInCount = uint32(nanosecondsInTick >> 8)
	}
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
	count := avr.TCNT0.Get()
	if avr.TIFR0.HasBits(avr.TIFR0_TOV0) {
		// Timer0 overflowed, but its interrupt has not run yet.
		count = avr.TCNT0.Get()
		t += nanosecondsInTick
	}
	t += uint64(uint32(count) * nanosecondsInCount)
	interrupt.Restore(state)
	return t
}

//go:linkname platformSleep runtime.platformSleep
func platformSleep(d uint64) {
	waitTill := platformTicks() + d
	for {
		now := platformTicks()
		if waitTill <= now {
			return
		}
		// Only a Timer0 overflow wakes the CPU, so poll for the last part of the sleep.
		if waitTill-now > nanosecondsInTick {
			devavr.Sleep()
		}
		if console.HasScheduler {
			return
		}
	}
}
