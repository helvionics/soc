//go:build soc.esp32p4

package deepsleep

import (
	"go.helvionics.tech/soc/mcu/espressif/esp32"
	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
	"runtime/interrupt"
	"runtime/volatile"
	"time"
	"unsafe"
)

// RetainedCount is the number of retained registers, LP_SYS LP_STORE2 and
// LP_STORE3. ADC calibration uses LP_STORE0 and LP_STORE1; ROM uses higher stores.
const RetainedCount = 2

const (
	lpPinCount = 16

	// RC_FAST_CLK approximate frequency (20 MHz on ESP32-P4).
	rcFastHz = 20_000_000

	// PMU wakeup enable bits on ESP32-P4 (verified via PMU.SLP_WAKEUP_STATUS0).
	pmuExt1WakeupEn    = 1 << 1
	pmuLPTimerWakeupEn = 1 << 13
)

var (
	sleepTime time.Duration
	wakeMask  uint32
	wakeLevel uint32

	retained = [RetainedCount]*volatile.Register32{&esp.LP_SYS.LP_STORE2, &esp.LP_SYS.LP_STORE3}
)

func init() {
	if esp32.ResetReason() != esp32.ResetDeepSleep {
		return
	}
	// Release any LP pads held across a previous deep sleep.
	esp.LP_PERI.SetCLK_EN_CK_EN_LP_IOMUX(1)
	esp.LP_PERI.SetRESET_EN_RST_EN_LP_IOMUX(0)
	esp.LP_IO_MUX.SetCLK_EN_REG_CLK_EN(1)
	held := esp.LP_IO_MUX.LP_PAD_HOLD.Get() & ((1 << lpPinCount) - 1)
	if held != 0 {
		for pin := esp32.Pin(0); pin < lpPinCount; pin++ {
			if held&(1<<pin) != 0 {
				lpPad(pin).ClearBits(esp.LP_IOMUX_PAD_MUX_SEL)
			}
		}
		esp.LP_IO_MUX.LP_PAD_HOLD.ClearBits(held)
	}
}

// WakeAfter sets the timer to wake the chip d after Sleep is called. Zero
// turns the timer off.
func WakeAfter(d time.Duration) error {
	if d < 0 {
		return ErrDuration
	}
	sleepTime = d
	return nil
}

// WakeOnPin wakes the chip when pin is at level. The LP GPIOs (GPIO0 to GPIO15)
// can wake the chip from deep sleep on the ESP32-P4.
func WakeOnPin(pin esp32.Pin, level bool) error {
	if pin >= lpPinCount {
		return ErrPin
	}
	bit := uint32(1) << pin
	wakeMask |= bit
	if level {
		wakeLevel |= bit
	} else {
		wakeLevel &^= bit
	}

	esp.LP_PERI.SetCLK_EN_CK_EN_LP_IOMUX(1)
	esp.LP_IO_MUX.SetCLK_EN_REG_CLK_EN(1)

	pad := lpPad(pin)
	cfg := pad.Get() &^ (esp.LP_IOMUX_PAD_FUN_SEL_Msk | esp.LP_IOMUX_PAD_RUE | esp.LP_IOMUX_PAD_RDE)
	cfg |= esp.LP_IOMUX_PAD_MUX_SEL | esp.LP_IOMUX_PAD_FUN_IE
	if level {
		cfg |= esp.LP_IOMUX_PAD_RDE
	} else {
		cfg |= esp.LP_IOMUX_PAD_RUE
	}
	pad.Set(cfg)
	return nil
}

// Sleep powers the chip down until a wake source fires. The wake is a reset.
// Sleep does not return; if the chip rejects the sleep it resets.
func Sleep() error {
	var wake uint32
	if wakeMask != 0 {
		esp.LP_IO_MUX.LP_PAD_HOLD.SetBits(wakeMask)
		esp.PMU.EXT_WAKEUP_CNTL.SetBits(esp.PMU_EXT_WAKEUP_CNTL_EXT_WAKEUP_STATUS_CLR)
		esp.PMU.EXT_WAKEUP_SEL.Set(wakeMask)
		esp.PMU.EXT_WAKEUP_LV.Set(wakeLevel)
		wake |= pmuExt1WakeupEn
	}

	slowHz := slowClockHz()
	if sleepTime > 0 {
		target := lpTicks() + durationTicks(sleepTime, slowHz)
		t := esp.LP_TIMER
		t.INT_CLR.Set(esp.RTC_TIMER_INT_CLR_SOC_WAKEUP)
		t.TAR0_LOW.Set(uint32(target))
		t.TAR0_HIGH.Set(uint32(target>>32)&0xFFFF | esp.RTC_TIMER_TAR0_HIGH_MAIN_TIMER_TAR_EN0)
		wake |= pmuLPTimerWakeupEn
	}

	pmuInit()
	pmuSleepInit(slowHz, wakeMask != 0)

	// Drop USB Serial/JTAG pull-ups so the host re-enumerates after wake.
	esp.USB_DEVICE.CONF0.Set(esp.USB_DEVICE.CONF0.Get()&^(esp.USB_DEVICE_CONF0_DP_PULLUP|esp.USB_DEVICE_CONF0_DM_PULLUP) |
		esp.USB_DEVICE_CONF0_PAD_PULL_OVERRIDE)

	interrupt.Disable()
	// Switch HP CPU back to XTAL so the PLL can power down.
	esp.LP_AON_CLKRST.SetLP_AONCLKRST_HP_CLK_CTRL_LP_AONCLKRST_HP_ROOT_CLK_SRC_SEL(0)

	p := esp.PMU
	p.SLP_WAKEUP_CNTL2.Set(wake)
	p.SLP_WAKEUP_CNTL1.Set(esp.PMU_SLP_WAKEUP_CNTL1_SLP_REJECT_EN)
	p.INT_CLR.Set(esp.PMU_INT_CLR_SOC_WAKEUP | esp.PMU_INT_CLR_SOC_SLEEP_REJECT)
	p.SLP_WAKEUP_CNTL4.Set(esp.PMU_SLP_WAKEUP_CNTL4_SLP_REJECT_CAUSE_CLR)
	p.SLP_WAKEUP_CNTL0.Set(esp.PMU_SLP_WAKEUP_CNTL0_SLEEP_REQ)
	for !p.INT_RAW.HasBits(esp.PMU_INT_RAW_SOC_WAKEUP | esp.PMU_INT_RAW_SOC_SLEEP_REJECT) {
	}

	esp32.CPUReset()
	return nil
}

// ReadRetained returns retained register i.
func ReadRetained(i int) uint32 {
	return retained[i].Get()
}

// WriteRetained sets retained register i. The value survives deep sleep and
// reset, not power on.
func WriteRetained(i int, value uint32) {
	retained[i].Set(value)
}

func pmuInit() {
	// Keep LP fast clock on RC_FAST (not XTAL, which powers down during sleep).
	esp.LP_AON_CLKRST.SetLP_AONCLKRST_LP_CLK_CONF_LP_AONCLKRST_FAST_CLK_SEL(0)

	p := esp.PMU
	// Switch HP rail back from DCDC to HP active LDO cleanly before deep sleep.
	p.SetHP_ACTIVE_HP_REGULATOR0_HP_ACTIVE_HP_REGULATOR_XPD(1)
	time.Sleep(time.Millisecond)
	p.SetDCM_CTRL_DCDC_ON_REQ(0)
	time.Sleep(time.Millisecond)

	const force = 0x3F
	p.POWER_PD_TOP_CNTL.ClearBits(force)
	p.POWER_PD_CNNT_CNTL.ClearBits(force)
	p.POWER_PD_HP_CPU_CNTL.ClearBits(force)
	p.POWER_PD_HPMEM_CNTL.ClearBits(force)
	p.POWER_PD_LPPERI_CNTL.ClearBits(force)
}

func pmuSleepInit(slowHz uint64, keepLP bool) {
	p := esp.PMU

	p.HP_SLEEP_DIG_POWER.Set(
		esp.PMU_HP_SLEEP_DIG_POWER_HP_SLEEP_PD_TOP_PD_EN |
			esp.PMU_HP_SLEEP_DIG_POWER_HP_SLEEP_PD_HP_CPU_PD_EN,
	)
	if keepLP {
		p.LP_SLEEP_LP_DIG_POWER.ClearBits(esp.PMU_LP_SLEEP_LP_DIG_POWER_LP_SLEEP_PD_LP_PERI_PD_EN)
	} else {
		p.LP_SLEEP_LP_DIG_POWER.SetBits(esp.PMU_LP_SLEEP_LP_DIG_POWER_LP_SLEEP_PD_LP_PERI_PD_EN)
	}
}

func lpPad(pin esp32.Pin) *volatile.Register32 {
	base := uintptr(unsafe.Pointer(&esp.LP_IO_MUX.PAD0))
	return (*volatile.Register32)(unsafe.Pointer(base + uintptr(pin)*4))
}

func lpTicks() uint64 {
	t := esp.LP_TIMER
	t.UPDATE.Set(esp.RTC_TIMER_UPDATE_MAIN_TIMER_UPDATE)
	return uint64(t.MAIN_BUF0_HIGH.Get()&0xFFFF)<<32 | uint64(t.MAIN_BUF0_LOW.Get())
}

func timerGroupClockEnable() {
	esp.HP_SYS_CLKRST.SetSOC_CLK_CTRL2_TIMERGRP0_APB_CLK_EN(1)
}
