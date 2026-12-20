//go:build (soc.nrf52832 || soc.nrf52833 || soc.nrf52840) && platform.hwrng

package nrf52

import _ "unsafe"

//go:linkname platformRand runtime.platformRand
func platformRand() (uint32, bool) {
	v, err := GetRNG()
	return v, err == nil
}
