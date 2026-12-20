//go:build (soc.esp32 || soc.esp32s3) && scheduler.none

package esp32

import "device"

func consoleYield() {
	device.Asm("waiti 0")
}
