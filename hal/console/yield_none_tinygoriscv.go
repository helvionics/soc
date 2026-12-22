//go:build scheduler.none && tinygo.riscv

package console

import "device/riscv"

// HasScheduler reports whether a TinyGo scheduler is active.
const HasScheduler = false

// Yield waits for an interrupt when no scheduler is active.
func Yield() { riscv.Asm("wfi") }
