//go:build soc.stm32 && platform.hwrng

package stm32

import _ "unsafe"

//go:linkname platformRand runtime.platformRand
func platformRand() (uint32, bool) {
	v, err := GetRNG()
	return v, err == nil
}
