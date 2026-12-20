//go:build soc.stm32 && !(soc.stm32f4 || soc.stm32h7)

package stm32

// InitUSB is a no-op on STM32 chips without a ported USB controller.
func InitUSB() {}
