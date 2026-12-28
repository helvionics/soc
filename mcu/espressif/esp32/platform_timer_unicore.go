//go:build (soc.esp32 || soc.esp32s3 || soc.esp32c3 || soc.esp32c5 || soc.esp32c6 || soc.esp32h2 || soc.esp32p4) && !scheduler.cores

package esp32

import "runtime/interrupt"

// lockTicks masks interrupts. A handler that reads the clock between the latch
// and the two register reads would replace the latched value.
func lockTicks() interrupt.State       { return interrupt.Disable() }
func unlockTicks(mask interrupt.State) { interrupt.Restore(mask) }
func sleepWokenCheck(core uint32) bool { return false }
