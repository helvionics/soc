//go:build (soc.esp32 || soc.esp32s3 || soc.esp32c3 || soc.esp32c5 || soc.esp32c6 || soc.esp32h2 || soc.esp32p4) && !scheduler.cores

package esp32

import "runtime/interrupt"

func lockTicks() interrupt.State        { return 0 }
func unlockTicks(interrupt.State)       {}
func sleepWokenCheck(core uint32) bool  { return false }
