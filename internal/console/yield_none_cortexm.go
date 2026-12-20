//go:build scheduler.none && cortexm

package console

import "device/arm"

// HasScheduler reports whether a TinyGo scheduler is active.
const HasScheduler = false

// Yield waits for an event when no scheduler is active.
func Yield() { arm.Asm("wfe") }
