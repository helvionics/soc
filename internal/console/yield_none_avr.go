//go:build scheduler.none && avr

package console

import "device/avr"

// HasScheduler reports whether a TinyGo scheduler is active.
const HasScheduler = false

// Yield sleeps until an interrupt when no scheduler is active on AVR.
func Yield() { avr.Asm("sleep") }
