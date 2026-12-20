//go:build (soc.esp32 || soc.esp32s3 || soc.esp32c3 || soc.esp32c5 || soc.esp32c6 || soc.esp32h2 || soc.esp32p4) && !scheduler.none

package esp32

import "runtime"

func consoleYield() {
	runtime.Gosched()
}
