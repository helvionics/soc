//go:build (soc.esp32 || soc.esp32s3 || soc.esp32c3 || soc.esp32c5 || soc.esp32c6 || soc.esp32h2 || soc.esp32p4) && platform.hwrng

package esp32

import _ "unsafe"

//go:linkname platformRand runtime.platformRand
func platformRand() (uint32, bool) {
	n, err := GetRNG()
	return n, err == nil
}
