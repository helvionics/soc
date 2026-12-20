//go:build soc.stm32

package stm32

import (
	"device/arm"
	_ "unsafe"
)

// PSRAM returns nil on STM32.
func PSRAM() []byte { return nil }

// CPUReset performs a Cortex-M system reset.
func CPUReset() { arm.SystemReset() }

func boardInit0()
func boardInit1()

//go:linkname platformInit0 runtime.platformInit0
//go:noheap
func platformInit0() {
	boardInit0()
	initPlatformChip()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	boardInit1()
}
