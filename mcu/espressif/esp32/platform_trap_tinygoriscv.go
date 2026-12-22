//go:build soc.esp32c3 || soc.esp32c5 || soc.esp32c6 || soc.esp32h2 || soc.esp32p4

package esp32

import cpu "go.helvionics.tech/soc/cpu/riscv"

// intc implements cpu.InterruptController for the interrupt controller of the
// chip.
type intc struct{}

//export handleInterrupt
func handleInterrupt() {
	cpu.HandleTrap(intc{})
}
