//go:build soc.esp32 || soc.esp32s3

package esp32

import (
	"device/xtensa"
	"runtime/interrupt"
	"runtime/volatile"
	"unsafe"

	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

const timerAlarmCPUInterrupt = 9

//go:extern _vector_table
var _vector_table [0]uintptr

var (
	interruptPending    [2]volatile.Register8
	timerAlarmInterrupt interrupt.Interrupt
)

// InitPlatform1 verifies external PSRAM after heap initialization.
func InitPlatform1() {
	checkPSRAM()
}

//go:linkname signalInterrupt runtime.signalInterrupt
func signalInterrupt() {
	interruptPending[xtensaCurrentCPU()].Set(1)
}

func xtensaCurrentCPU() uint32 {
	return esp.CurrentCPU()
}

func interruptInit() {
	xtensa.WriteINTENABLE(0)
	xtensa.WriteVECBASE(uintptr(unsafe.Pointer(&_vector_table)))
	ps := xtensa.ReadPS()
	ps &^= 0x1F
	ps |= 0x20
	xtensa.EnableInterrupts(ps)
}

func timerAlarmHandler(interrupt.Interrupt) {
	esp.TIMG0.INT_ENA.ClearBits(esp.TIMG_INT_ENA_T0)
	esp.TIMG0.INT_CLR.Set(esp.TIMG_INT_CLR_T0)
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
	core := xtensaCurrentCPU()
	target := readTimerTicks() + ticks
	for readTimerTicks() < target {
		interruptPending[core].Set(0)
		esp.TIMG0.T[0].ALARMLO.Set(uint32(target))
		esp.TIMG0.T[0].ALARMHI.Set(uint32(target >> 32))
		esp.TIMG0.T[0].CONFIG.SetBits(esp.TIMG_T_CONFIG_ALARM_EN)
		esp.TIMG0.INT_CLR.Set(esp.TIMG_INT_CLR_T0)
		esp.TIMG0.INT_ENA.SetBits(esp.TIMG_INT_ENA_T0)
		for interruptPending[core].Get() == 0 {
			if readTimerTicks() >= target || sleepWokenCheck(core) {
				return
			}
			waitForInterrupt(core)
		}
	}
}
