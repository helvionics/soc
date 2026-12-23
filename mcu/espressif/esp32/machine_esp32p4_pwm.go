//go:build soc.esp32p4

package esp32

import (
	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
	"runtime/volatile"
	"unsafe"
)

// LEDC on the ESP32-P4 has 4 timers and 8 low-speed channels.
// Fade settings live in the gamma RAM at LEDC + 0x400.

// LEDC_LS_SIG_OUT0_IDX is the GPIO matrix signal index for LEDC channel 0.
const LEDC_LS_SIG_OUT0_IDX = 126

const ledcChannelsP4 = 8

// NewLEDCPWM returns a LEDC PWM controller for timerNum (0..3).
func NewLEDCPWM(timerNum uint8) *LEDCPWM {
	return &LEDCPWM{
		SigOutBase:  LEDC_LS_SIG_OUT0_IDX,
		NumChannels: ledcChannelsP4,
		timerNum:    timerNum,
	}
}

// ledcGammaRAM is LEDC + 0x400 (0x500d3400); each channel has 16 entries of 4 bytes.
const ledcGammaRAM = 0x500d3400

// enableClock turns the LEDC hardware on and picks the 80 MHz PLL_F80M clock.
func (pwm *LEDCPWM) enableClock() {
	if !ledcStarted {
		esp.HP_SYS_CLKRST.SetSOC_CLK_CTRL3_LEDC_APB_CLK_EN(1)
		esp.HP_SYS_CLKRST.SetHP_RST_EN1_RST_EN_LEDC(1)
		esp.HP_SYS_CLKRST.SetHP_RST_EN1_RST_EN_LEDC(0)
		ledcStarted = true
	}
	// SEL encoding: 0=XTAL(40MHz), 1=RC_FAST, 2=PLL_F80M(80MHz).
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL22_LEDC_CLK_SRC_SEL(2)
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL22_LEDC_CLK_EN(1)
	esp.LEDC.SetCONF_APB_CLK_SEL(1)
	esp.LEDC.SetCONF_CLK_EN(1)
}

func (pwm *LEDCPWM) setTimerConf(dutyRes uint8, divReg uint32) {
	t := &esp.LEDC.TIMER[pwm.timerNum]
	t.SetCONF_DUTY_RES(uint32(dutyRes))
	t.SetCONF_CLK_DIV(divReg)
	t.SetCONF_TICK_SEL(0)
	t.SetCONF_PAUSE(0)
	t.SetCONF_RST(1)
	t.SetCONF_RST(0)
	t.SetCONF_PARA_UP(1)
}

// chanDisable stops a channel from driving its pin.
func chanDisable(ch uint8) {
	c := &esp.LEDC.CH[ch]
	c.SetCONF0_SIG_OUT_EN(0)
	c.SetCONF0_PARA_UP(1)
}

// chanOp sets up a channel or changes its duty.
func (pwm *LEDCPWM) chanOp(ch uint8, op ledcChanOp, duty uint32) {
	c := &esp.LEDC.CH[ch]
	switch op {
	case ledcChanOpInit:
		c.SetCONF0_TIMER_SEL(uint32(pwm.timerNum))
		c.SetCONF0_IDLE_LV(0)
		c.SetHPOINT(0)
		c.SetDUTY(0)
		// Enable gamma RAM clock for this channel while writing entry 0.
		gammaClkBit := uint32(1) << (esp.LEDC_CONF_GAMMA_RAM_CLK_EN_CH0_Pos + uint32(ch))
		esp.LEDC.CONF.SetBits(gammaClkBit)
		// Entry 0: duty_inc 1, duty_cycle 1, scale 0, duty_num 0.
		entry := (*volatile.Register32)(unsafe.Pointer(uintptr(ledcGammaRAM + uint32(ch)*64)))
		entry.Set(1 | 1<<1)
		esp.LEDC.CH_GAMMA_CONF[ch].Set(1 << esp.LEDC_CH_GAMMA_CONF_CH_GAMMA_ENTRY_NUM_Pos)
		esp.LEDC.CONF.ClearBits(gammaClkBit)
		c.SetCONF1_DUTY_START(1)
		c.SetCONF0_SIG_OUT_EN(1)
		c.SetCONF0_PARA_UP(1)
	case ledcChanOpSetDuty:
		c.SetDUTY(duty)
		c.SetCONF1_DUTY_START(1)
		c.SetCONF0_SIG_OUT_EN(1)
		c.SetCONF0_PARA_UP(1)
	}
}
