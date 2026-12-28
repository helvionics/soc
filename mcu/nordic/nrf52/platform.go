//go:build soc.nrf52832 || soc.nrf52833 || soc.nrf52840

package nrf52

import (
	"device/arm"
	"runtime/interrupt"
	"runtime/volatile"
	_ "unsafe"

	"go.helvionics.tech/soc/hal/console"
	nrf "go.helvionics.tech/soc/mcu/nordic/nrf52/reg"
)

// HasLowFrequencyCrystal controls whether LFCLK uses the external 32.768 kHz
// crystal (set from platformInit0 via SetHasLowFrequencyCrystal).
var hasLFXtal bool

// SetHasLowFrequencyCrystal selects the external 32.768 kHz crystal for LFCLK.
// Must be called from platformInit0 before InitPlatform0 starts LFCLK.
//
//go:noheap
func SetHasLowFrequencyCrystal(enable bool) {
	hasLFXtal = enable
}

// PSRAM returns nil on nRF52 (no external XIP PSRAM).
func PSRAM() []byte { return nil }

// CPUReset performs a Cortex-M system reset.
func CPUReset() { arm.SystemReset() }

//go:linkname systemInit SystemInit
func systemInit()

// InitPlatform0 disables FPU (if present), runs SystemInit, and starts LFCLK and RTC1.
// Call SetHasLowFrequencyCrystal(true) beforehand if the board has an external 32.768 kHz crystal.
// Must be called from the board's runtime.platformInit0 before heap init.
//
//go:noheap
func InitPlatform0() {
	if nrf.FPUPresent {
		arm.SCB.CPACR.Set(0) // disable FPU if it is enabled
	}
	systemInit()
	initLFCLK()
	initRTC()
}

//go:noheap
func initLFCLK() {
	if hasLFXtal {
		nrf.CLOCK.LFCLKSRC.Set(nrf.CLOCK_LFCLKSTAT_SRC_Xtal)
	}
	nrf.CLOCK.TASKS_LFCLKSTART.Set(1)
	for nrf.CLOCK.EVENTS_LFCLKSTARTED.Get() == 0 {
	}
	nrf.CLOCK.EVENTS_LFCLKSTARTED.Set(0)
}

var (
	rtcOverflows volatile.Register32
	rtcWakeup    volatile.Register8
)

//go:noheap
func initRTC() {
	nrf.RTC1.TASKS_START.Set(1)
	intr := interrupt.New(nrf.IRQ_RTC1, handleRTC1IRQ)
	nrf.RTC1.INTENSET.Set(nrf.RTC_INTENSET_OVRFLW)
	intr.SetPriority(0xc0)
	intr.Enable()
}

func handleRTC1IRQ(intr interrupt.Interrupt) {
	if nrf.RTC1.EVENTS_COMPARE[0].Get() != 0 {
		nrf.RTC1.EVENTS_COMPARE[0].Set(0)
		nrf.RTC1.INTENCLR.Set(nrf.RTC_INTENSET_COMPARE0)
		nrf.RTC1.EVENTS_COMPARE[0].Set(0)
		rtcWakeup.Set(1)
	}
	if nrf.RTC1.EVENTS_OVRFLW.Get() != 0 {
		nrf.RTC1.EVENTS_OVRFLW.Set(0)
		rtcOverflows.Set(rtcOverflows.Get() + 1)
	}
}

func rawRTCTicks() uint64 {
	for {
		mask := interrupt.Disable()
		counter := uint32(nrf.RTC1.COUNTER.Get())
		overflows := rtcOverflows.Get()
		hasOverflow := nrf.RTC1.EVENTS_OVRFLW.Get() != 0
		interrupt.Restore(mask)

		if hasOverflow {
			continue
		}
		return uint64(overflows)<<24 + uint64(counter)
	}
}

//go:linkname platformTickNS runtime.platformTickNS
func platformTickNS() uint64 {
	return 1
}

//go:linkname platformTicks runtime.platformTicks
func platformTicks() uint64 {
	// Convert 32768 Hz RTC ticks to nanoseconds: ticks * 1e9 / 32768 = ticks * 1953125 / 64.
	return rawRTCTicks() * 1953125 / 64
}

//go:linkname platformSleep runtime.platformSleep
func platformSleep(ns uint64) {
	// Convert nanoseconds to 32768 Hz RTC ticks: ns * 32768 / 1e9 = ns * 64 / 1953125.
	d := (ns / 1953125) * 64 + ((ns % 1953125) * 64) / 1953125
	if d == 0 {
		d = 1
	}
	for d != 0 {
		ticks := uint32(d) & 0x7fffff
		if d > 0x7fffff {
			ticks = 0x7fffff
		}
		rtcSleep(ticks)
		if console.HasScheduler {
			// Recheck runnable tasks and deadlines after an interrupt.
			return
		}
		d -= uint64(ticks)
	}
}

func rtcSleep(ticks uint32) {
	nrf.RTC1.INTENSET.Set(nrf.RTC_INTENSET_COMPARE0)
	rtcWakeup.Set(0)
	if ticks == 1 {
		ticks = 2
	}
	target := (nrf.RTC1.COUNTER.Get() + ticks) & 0x00ffffff
	nrf.RTC1.CC[0].Set(target)
	if remaining := (target - nrf.RTC1.COUNTER.Get()) & 0x00ffffff; remaining < 2 || remaining > ticks {
		return
	}
	for rtcWakeup.Get() == 0 {
		arm.WFE()
		if console.HasScheduler {
			nrf.RTC1.INTENCLR.Set(nrf.RTC_INTENSET_COMPARE0)
			nrf.RTC1.EVENTS_COMPARE[0].Set(0)
			return
		}
	}
}
