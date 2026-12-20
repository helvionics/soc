//go:build soc.stm32 && platform.hwrng

package stm32

import stm32 "github.com/helvionics/soc/mcu/st/stm32/reg"

var rngInitDone = false

const RNG_MAX_READ_RETRIES = 1000

// GetRNG returns 32 bits of cryptographically secure random data
func GetRNG() (uint32, error) {
	if !rngInitDone {
		initRNG()
		rngInitDone = true
	}

	if stm32.RNG.SR.HasBits(stm32.RNG_SR_CECS) {
		return 0, ErrClockRNG
	}
	if stm32.RNG.SR.HasBits(stm32.RNG_SR_SECS) {
		return 0, ErrSeedRNG
	}

	cnt := RNG_MAX_READ_RETRIES
	for !stm32.RNG.SR.HasBits(stm32.RNG_SR_DRDY) {
		cnt--
		if cnt == 0 {
			return 0, ErrTimeoutRNG
		}
	}

	ret := stm32.RNG.DR.Get()
	return ret, nil
}
