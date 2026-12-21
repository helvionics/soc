//go:build soc.sam && platform.hwrng

package sam

import _ "unsafe"

// HALGetRNG returns a 32-bit hardware random number.
func HALGetRNG() (uint32, error) { return GetRNG() }

//go:linkname platformRand runtime.platformRand
func platformRand() (uint32, bool) {
	v, err := GetRNG()
	return v, err == nil
}
