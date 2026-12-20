//go:build soc.stm32 && !platform.hwrng

package stm32

// HALGetRNG returns an error on STM32 chips without a hardware RNG.
func HALGetRNG() (uint32, error) { return 0, errNotSupported }
