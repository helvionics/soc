//go:build (soc.rp2040 || soc.rp2350) && platform.hwrng

package rp2

import _ "unsafe"

//go:linkname platformRand runtime.platformRand
func platformRand() (uint32, bool) {
	n, err := GetRNG()
	return n, err == nil
}
