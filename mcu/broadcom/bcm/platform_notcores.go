//go:build soc.bcm && !scheduler.cores

package bcm

import _ "unsafe"

//go:linkname platformSleep runtime.platformSleep
func platformSleep(d uint64) {
	end := platformTicks() + d
	for platformTicks() < end {
	}
}

//export bcm283x_return_to_uboot
func returnToUBoot(code int)

//go:linkname platformExit runtime.platformExit
func platformExit(code int) {
	returnToUBoot(code)
}
