//go:build soc.stm32 && platform.hwrng

package stm32

// HALGetRNG returns a 32-bit hardware random number.
func HALGetRNG() (uint32, error) { return GetRNG() }
