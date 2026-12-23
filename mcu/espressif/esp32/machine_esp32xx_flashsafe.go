//go:build soc.esp32c3 || soc.esp32c5 || soc.esp32c6 || soc.esp32p4

package esp32

import "runtime/interrupt"

func flashSafeEnter() (interrupt.State, bool) {
	return interrupt.Disable(), false
}

func flashSafeExit(state interrupt.State, _ bool) {
	interrupt.Restore(state)
}
