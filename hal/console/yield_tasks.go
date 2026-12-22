//go:build !scheduler.none

package console

import "runtime"

// HasScheduler reports whether a TinyGo scheduler is active.
const HasScheduler = true

// Yield yields to the scheduler while polling for console input.
func Yield() { runtime.Gosched() }
