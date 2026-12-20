//go:build scheduler.none && xtensa

package console

// HasScheduler reports whether a TinyGo scheduler is active.
const HasScheduler = false

// Yield is a polling no-op on Xtensa without a scheduler.
func Yield() {}
