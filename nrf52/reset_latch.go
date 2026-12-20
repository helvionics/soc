//go:build soc.nrf52832 || soc.nrf52833 || soc.nrf52840

package nrf52

var (
	resetFlags     uint32
	resetFlagsRead bool
)

// ResetReasonRaw returns the chip specific reset flags.
//
// The flags add up over resets until cleared. The first call reads and clears
// them, and later calls return the same value. Call it early in main so that
// the next reset starts from a clean state.
func ResetReasonRaw() uint32 {
	if !resetFlagsRead {
		resetFlags = readAndClearResetFlags()
		resetFlagsRead = true
	}
	return resetFlags
}
