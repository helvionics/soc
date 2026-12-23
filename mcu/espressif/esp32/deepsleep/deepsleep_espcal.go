//go:build soc.esp32c3 || soc.esp32s3 || soc.esp32c5 || soc.esp32c6 || soc.esp32p4

package deepsleep

import esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"

const (
	xtalHz           = 40_000_000
	slowCalCycles    = 1024
	slowClockDefault = 136_000
)

// slowClockHz measures the RC slow clock against the crystal, ESP-IDF
// rtc_time.c rtc_clk_cal_internal.
func slowClockHz() uint64 {
	timerGroupClockEnable()
	t := esp.TIMG0
	t.SetRTCCALICFG_RTC_CALI_CLK_SEL(0)
	t.SetRTCCALICFG_RTC_CALI_START_CYCLING(0)
	t.SetRTCCALICFG_RTC_CALI_MAX(slowCalCycles)
	t.SetRTCCALICFG2_RTC_CALI_TIMEOUT_THRES(slowCalCycles << 10)
	t.SetRTCCALICFG_RTC_CALI_START(0)
	t.SetRTCCALICFG_RTC_CALI_START(1)

	var cal uint32
	for {
		if t.GetRTCCALICFG_RTC_CALI_RDY() != 0 {
			cal = t.GetRTCCALICFG1_RTC_CALI_VALUE()
			break
		}
		if t.GetRTCCALICFG2_RTC_CALI_TIMEOUT() != 0 {
			break
		}
	}
	t.SetRTCCALICFG_RTC_CALI_START(0)

	if cal == 0 {
		return slowClockDefault
	}
	return uint64(xtalHz) * slowCalCycles / uint64(cal)
}
