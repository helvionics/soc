//go:build soc.esp32p4

package esp32

import (
	"device/riscv"
	_ "unsafe"

	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

const (
	timerDivider = 2
	nsPerTick    = 50
	timerConfig  = esp.TIMG_T_CONFIG_EN | esp.TIMG_T_CONFIG_INCREASE | timerDivider<<esp.TIMG_T_CONFIG_DIVIDER_Pos
	clicAttr     = esp.CLICAttrEdge
)

func clicCurrentCPU() uint32 {
	return uint32(riscv.MHARTID.Get() % 2)
}

//go:linkname platformInit0 runtime.platformInit0
//go:noheap
func platformInit0() {
	interruptInit()
	initTimer()
	startPSRAM()
	boardInit0()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	EnableCPLL360()
	boardInit1()
	checkPSRAM()
}

//go:linkname platformSleep runtime.platformSleep
func platformSleep(ticks uint64) {
	FlushSerial()
	core := clicCurrentCPU()
	target := readTimerTicks() + ticks
	for readTimerTicks() < target && !sleepWokenCheck(core) {
	}
}
