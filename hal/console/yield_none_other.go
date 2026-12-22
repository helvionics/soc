//go:build scheduler.none && !avr && !cortexm && !tinygo.riscv

package console

// HasScheduler reports whether a TinyGo scheduler is active.
const HasScheduler = false

// Yield is a polling no-op when no scheduler is active on this architecture.
func Yield() {}
