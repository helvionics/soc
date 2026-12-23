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

// InitPlatform0 configures interrupts and timers.
// Must be called from the board's runtime.platformInit0 before heap init.
//
//go:noheap
func InitPlatform0() {
	interruptInit()
	initTimer()
}

// InitPlatform1 switches to CPLL 360 MHz and starts PSRAM (which allocates and
// therefore runs after heap init). Boards should call CheckPSRAM() after
// initConsole() so any PSRAM failure panic is visible.
func InitPlatform1() {
	EnableCPLL360()
	startPSRAM()
}

//go:linkname printlock runtime.printlock
func printlock()

//go:linkname printunlock runtime.printunlock
func printunlock()

//go:linkname platformSleep runtime.platformSleep
func platformSleep(ticks uint64) {
	printlock()
	FlushSerial()
	printunlock()
	core := clicCurrentCPU()
	target := readTimerTicks() + ticks
	for readTimerTicks() < target && !sleepWokenCheck(core) {
	}
}
