//go:build soc.rp2040

package deepsleep

import (
	"device/arm"
	"runtime/interrupt"
	"runtime/volatile"
	"time"
	"unsafe"

	"github.com/helvionics/soc/mcu/raspberrypi/rp2"
	rp "github.com/helvionics/soc/mcu/raspberrypi/rp2/reg"
)

// RetainedCount is the number of retained registers, WATCHDOG SCRATCH0 to
// SCRATCH2. SCRATCH3 marks the deep sleep reset, the bootrom uses SCRATCH4 to SCRATCH7.
const RetainedCount = 3

const (
	// Same value as machine_rp2040_reset.go.
	deepSleepMagic = 0x6473_6C70

	// RP2040 datasheet section 2.16.7, XOSC DORMANT register.
	xoscDormant = 0x636F_6D61

	// RP2040 datasheet section 2.17.8, ROSC CTRL register.
	roscEnable = 0xFAB

	pinCount = 30
)

var (
	sleepTime time.Duration
	wakeMask  uint32
	wakeHigh  uint32

	retained = [RetainedCount]*volatile.Register32{&rp.WATCHDOG.SCRATCH0, &rp.WATCHDOG.SCRATCH1, &rp.WATCHDOG.SCRATCH2}
)

// WakeAfter sets the timer to wake the chip d after Sleep is called. Zero
// turns the timer off.
func WakeAfter(d time.Duration) error {
	if d < 0 {
		return ErrDuration
	}
	sleepTime = d
	return nil
}

// WakeOnPin wakes the chip when pin is at level. Any GPIO can wake the chip,
// each with its own level.
func WakeOnPin(pin rp2.Pin, level bool) error {
	if pin >= pinCount {
		return ErrPin
	}
	bit := uint32(1) << pin
	wakeMask |= bit
	mode := rp2.PinInputPullup
	if level {
		wakeHigh |= bit
		mode = rp2.PinInputPulldown
	} else {
		wakeHigh &^= bit
	}
	pin.Configure(rp2.PinConfig{Mode: mode})
	return nil
}

// Sleep stops the chip until a wake source fires, then resets it.
func Sleep() error {
	interrupt.Disable()

	// Detach from USB so the host enumerates the board again after the reset.
	if rp.RESETS.RESET_DONE.HasBits(rp.RESETS_RESET_DONE_USBCTRL) {
		rp.USBCTRL_REGS.SetSIE_CTRL_PULLUP_EN(0)
	}

	// Run everything from the crystal and stop the PLLs.
	c := rp.CLOCKS
	c.CLK_SYS_CTRL.ClearBits(rp.CLOCKS_CLK_SYS_CTRL_SRC_Msk)
	for c.CLK_SYS_SELECTED.Get() != 1 {
	}
	c.CLK_USB_CTRL.ClearBits(rp.CLOCKS_CLK_USB_CTRL_ENABLE)
	c.CLK_ADC_CTRL.ClearBits(rp.CLOCKS_CLK_ADC_CTRL_ENABLE)
	const pllOff = rp.PLL_SYS_PWR_PD | rp.PLL_SYS_PWR_DSMPD | rp.PLL_SYS_PWR_POSTDIVPD | rp.PLL_SYS_PWR_VCOPD
	rp.PLL_SYS.PWR.Set(pllOff)
	rp.PLL_USB.PWR.Set(pllOff)

	if sleepTime > 0 {
		sleepUntilTimer()
	} else {
		dormantUntilPin()
	}

	rp.WATCHDOG.SCRATCH3.Set(deepSleepMagic)
	rp2.CPUReset()
	return nil
}

func dormantUntilPin() {
	for i := uint32(0); i < 4; i++ {
		pinIntReg(&rp.IO_BANK0.DORMANT_WAKE_INTE0, i).Set(pinLevels(i))
	}
	rosc := rp.ROSC.CTRL.Get()
	rp.ROSC.CTRL.Set(rosc&^rp.ROSC_CTRL_ENABLE_Msk | rp.ROSC_CTRL_ENABLE_DISABLE<<rp.ROSC_CTRL_ENABLE_Pos)

	rp.XOSC.DORMANT.Set(xoscDormant)
	for !rp.XOSC.STATUS.HasBits(rp.XOSC_STATUS_STABLE) {
	}

	// The clocks block resets to ROSC, so start it again before the reset.
	rp.ROSC.CTRL.Set(rosc&^rp.ROSC_CTRL_ENABLE_Msk | roscEnable<<rp.ROSC_CTRL_ENABLE_Pos)
}

func sleepUntilTimer() {
	t := rp.TIMER
	target := timerUs() + uint64(sleepTime/time.Microsecond)

	arm.NVIC.ICER[0].Set(0xffff_ffff)
	arm.NVIC.ICPR[0].Set(0xffff_ffff)

	sleepEn0 := uint32(0)
	if wakeMask != 0 {
		for i := uint32(0); i < 4; i++ {
			pinIntReg(&rp.IO_BANK0.PROC0_INTE0, i).Set(pinLevels(i))
		}
		arm.EnableIRQ(rp.IRQ_IO_IRQ_BANK0)
		sleepEn0 = rp.CLOCKS_SLEEP_EN0_CLK_SYS_IO
	}
	rp.CLOCKS.SLEEP_EN0.Set(sleepEn0)
	rp.CLOCKS.SLEEP_EN1.Set(rp.CLOCKS_SLEEP_EN1_CLK_SYS_TIMER)
	t.INTE.SetBits(rp.TIMER_INTE_ALARM_3)
	arm.EnableIRQ(rp.IRQ_TIMER_IRQ_3)
	rp.PPB.SCR.SetBits(rp.PPB_SCR_SLEEPDEEP)

	for timerUs() < target {
		t.INTR.Set(rp.TIMER_INTE_ALARM_3)
		arm.ClearPendingIRQ(rp.IRQ_TIMER_IRQ_3)
		alarm := min(target, timerUs()+1<<31)
		t.ALARM3.Set(uint32(alarm))
		if timerUs() >= alarm {
			t.ARMED.Set(1 << 3)
			continue
		}
		arm.WFI()
		if wakeMask != 0 && pinIntPending() {
			return
		}
	}
}

func pinLevels(i uint32) uint32 {
	v := uint32(0)
	for j := uint32(0); j < 8; j++ {
		bit := uint32(1) << (8*i + j)
		if wakeMask&bit == 0 {
			continue
		}
		if wakeHigh&bit != 0 {
			v |= 2 << (4 * j)
		} else {
			v |= 1 << (4 * j)
		}
	}
	return v
}

func pinIntPending() bool {
	for i := uint32(0); i < 4; i++ {
		if pinIntReg(&rp.IO_BANK0.PROC0_INTS0, i).Get() != 0 {
			return true
		}
	}
	return false
}

func pinIntReg(first *volatile.Register32, i uint32) *volatile.Register32 {
	return (*volatile.Register32)(unsafe.Add(unsafe.Pointer(first), i*4))
}

func timerUs() uint64 {
	t := rp.TIMER
	hi := t.TIMERAWH.Get()
	for {
		lo := t.TIMERAWL.Get()
		next := t.TIMERAWH.Get()
		if next == hi {
			return uint64(hi)<<32 | uint64(lo)
		}
		hi = next
	}
}

// ReadRetained returns retained register i.
func ReadRetained(i int) uint32 {
	return retained[i].Get()
}

// WriteRetained sets retained register i.
func WriteRetained(i int, value uint32) {
	retained[i].Set(value)
}
