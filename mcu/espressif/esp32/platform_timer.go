//go:build soc.esp32 || soc.esp32s3 || soc.esp32c3 || soc.esp32c5 || soc.esp32c6 || soc.esp32h2 || soc.esp32p4

package esp32

import (
	_ "unsafe"

	esp "github.com/helvionics/soc/mcu/espressif/esp32/reg"
)

func initTimer() {
	esp.TIMG0.T[0].CONFIG.Set(timerConfig)
	esp.TIMG0.T[0].LOADLO.Set(0)
	esp.TIMG0.T[0].LOADHI.Set(0)
	esp.TIMG0.T[0].LOAD.Set(0)
}

func readTimerTicks() uint64 {
	mask := lockTicks()
	esp.TIMG0.T[0].UPDATE.Set(esp.TIMG_T_UPDATE_UPDATE)
	for esp.TIMG0.T[0].UPDATE.Get()&esp.TIMG_T_UPDATE_UPDATE != 0 {
	}
	t := uint64(esp.TIMG0.T[0].LO.Get()) | uint64(esp.TIMG0.T[0].HI.Get())<<32
	unlockTicks(mask)
	return t
}

//go:linkname platformTicks runtime.platformTicks
func platformTicks() uint64 {
	return readTimerTicks()
}

//go:linkname platformTickNS runtime.platformTickNS
func platformTickNS() uint64 {
	return nsPerTick
}
