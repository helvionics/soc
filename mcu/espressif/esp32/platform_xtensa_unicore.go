//go:build (soc.esp32 || soc.esp32s3) && !scheduler.cores

package esp32

import (
	"runtime/interrupt"
	_ "unsafe"
)

//go:linkname espEnterFlashSafeSection runtime.espEnterFlashSafeSection
func espEnterFlashSafeSection() (interrupt.State, bool) {
	return interrupt.Disable(), false
}

//go:linkname espExitFlashSafeSection runtime.espExitFlashSafeSection
func espExitFlashSafeSection(state interrupt.State, _ bool) {
	interrupt.Restore(state)
}
