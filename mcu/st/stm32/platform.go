//go:build soc.stm32

package stm32

import (
	"device/arm"
)

// PSRAM returns nil on STM32.
func PSRAM() []byte { return nil }

// CPUReset performs a Cortex-M system reset.
func CPUReset() { arm.SystemReset() }

// InitPlatform0 initializes chip clocks, timers, and flash wait states.
// Must be called from the board's runtime.platformInit0 before heap init.
//
//go:noheap
func InitPlatform0() {
	initPlatformChip()
}
