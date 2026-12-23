//go:build soc.esp32p4

package esp32

import (
	"device/riscv"
	"errors"
	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

// ADC1 channels 0..7 are on GPIO16..GPIO23.
// ADC2 channels 0..5 are on GPIO49..GPIO54.
const (
	ADC0 Pin = GPIO16
	ADC1 Pin = GPIO17
	ADC2 Pin = GPIO18
	ADC3 Pin = GPIO19
	ADC4 Pin = GPIO20
	ADC5 Pin = GPIO21
	ADC6 Pin = GPIO22
	ADC7 Pin = GPIO23
)

// InitADC initialises the LP_ADC (RTC SAR ADC1 and ADC2) for oneshot readings.
func InitADC() {
	esp.LP_PERI.SetCLK_EN_CK_EN_LP_ADC(1)
	esp.LP_PERI.SetRESET_EN_RST_EN_LP_ADC(0)
	esp.LP_PERI.SetADC_CTRL_SAR1_CLK_FORCE_ON(1)
	esp.LP_PERI.SetADC_CTRL_SAR2_CLK_FORCE_ON(1)
	esp.LP_PERI.SetADC_CTRL_LPADC_SAR1_DIV_NUM(2)
	esp.LP_PERI.SetADC_CTRL_LPADC_SAR2_DIV_NUM(2)
	riscv.Fence()
	for i := 0; i < 200; i++ {
		riscv.Asm("nop")
	}

	esp.LP_ADC.SetREG_CLKEN_CLK_EN(1)
	esp.LP_ADC.SetFORCE_WPD_SAR_FORCE_XPD_SAR1(3)
	esp.LP_ADC.SetFORCE_WPD_SAR_FORCE_XPD_SAR2(3)

	// SAR1 (ADC1): RTC controller owns oneshot measurements, 12 dB attenuation (3) on all channels.
	esp.LP_ADC.SetMEAS1_MUX_SAR1_DIG_FORCE(0)
	esp.LP_ADC.SetREADER1_CTRL_SAR1_CLK_DIV(2)
	esp.LP_ADC.SetREADER1_CTRL_SAR1_CLK_GATED(1)
	esp.LP_ADC.SetREADER1_CTRL_SAR1_DATA_INV(0)
	esp.LP_ADC.SetMEAS1_CTRL2_SAR1_EN_PAD_FORCE(1)
	esp.LP_ADC.SetMEAS1_CTRL2_MEAS1_START_FORCE(1)
	esp.LP_ADC.ATTEN1.Set(0xffffffff)

	// SAR2 (ADC2): RTC controller owns oneshot measurements, 12 dB attenuation (3) on all channels.
	esp.LP_ADC.SetMEAS2_MUX_SAR2_RTC_FORCE(1)
	esp.LP_ADC.SetREADER2_CTRL_SAR2_CLK_DIV(2)
	esp.LP_ADC.SetREADER2_CTRL_SAR2_CLK_GATED(1)
	esp.LP_ADC.SetREADER2_CTRL_SAR2_DATA_INV(0)
	esp.LP_ADC.SetMEAS2_CTRL2_SAR2_EN_PAD_FORCE(1)
	esp.LP_ADC.SetMEAS2_CTRL2_MEAS2_START_FORCE(1)
	esp.LP_ADC.ATTEN2.Set(0xffffffff)
}

func adcPinChannel(p Pin) (unit uint8, ch uint8, ok bool) {
	switch {
	case p >= GPIO16 && p <= GPIO23:
		return 1, uint8(p - GPIO16), true
	case p >= GPIO49 && p <= GPIO54:
		return 2, uint8(p - GPIO49), true
	default:
		return 0, 0, false
	}
}

// Configure configures the ADC pin in analog mode.
func (a ADC) Configure(config ADCConfig) error {
	if _, _, ok := adcPinChannel(a.Pin); !ok {
		return errors.New("invalid ADC pin for ESP32-P4")
	}
	a.Pin.Configure(PinConfig{Mode: PinAnalog})
	return nil
}

// Get performs a single 12-bit ADC conversion and returns a 16-bit value.
func (a ADC) Get() uint16 {
	unit, ch, ok := adcPinChannel(a.Pin)
	if !ok {
		return 0
	}
	if unit == 1 {
		esp.LP_ADC.SetMEAS1_CTRL2_SAR1_EN_PAD(1 << ch)
		esp.LP_ADC.SetMEAS1_CTRL2_MEAS1_START_SAR(0)
		esp.LP_ADC.SetMEAS1_CTRL2_MEAS1_START_SAR(1)
		for esp.LP_ADC.GetMEAS1_CTRL2_MEAS1_DONE_SAR() == 0 {
		}
		raw := esp.LP_ADC.GetMEAS1_CTRL2_MEAS1_DATA_SAR() & 0xfff
		esp.LP_ADC.SetMEAS1_CTRL2_MEAS1_START_SAR(0)
		return uint16(raw) << 4
	}
	esp.LP_ADC.SetMEAS2_CTRL2_SAR2_EN_PAD(1 << ch)
	esp.LP_ADC.SetMEAS2_CTRL2_MEAS2_START_SAR(0)
	esp.LP_ADC.SetMEAS2_CTRL2_MEAS2_START_SAR(1)
	for esp.LP_ADC.GetMEAS2_CTRL2_MEAS2_DONE_SAR() == 0 {
	}
	raw := esp.LP_ADC.GetMEAS2_CTRL2_MEAS2_DATA_SAR() & 0xfff
	esp.LP_ADC.SetMEAS2_CTRL2_MEAS2_START_SAR(0)
	return uint16(raw) << 4
}
