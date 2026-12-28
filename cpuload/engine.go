package cpuload

import (
	"sync/atomic"
	"unsafe"
)

// The runtime uses the same numbers in cpuload_on.go.
const (
	stateSched = iota
	stateIdle
	stateSpin
	stateGC
	stateISR
	stateUser // First of MaxWorkloads states.

	numStates = stateUser + MaxWorkloads
)

// hardware is the part of the engine that depends on the target.
type hardware interface {
	// clock returns the current tick. All cores share the clock.
	clock() uint64

	// disable masks interrupts on the calling core. restore undoes it.
	disable() uintptr
	restore(mask uintptr)
}

// coreState is the record of one core. Only that core writes it.
type coreState struct {
	seq   atomic.Uint32 // Odd while the owning core updates the record.
	state uint8
	since uint64 // Tick of the last switch.
	ticks [numStates]uint64
}

// switchTo bills the time since the last switch to the current state, makes
// state the current one, and returns the old one. The caller masks interrupts
// and runs on the core that owns c.
func switchTo[H hardware](h H, c *coreState, state uint8) uint8 {
	c.seq.Add(1)
	// Read the clock while seq is odd. A reader could otherwise report a later
	// time for the old state than this bills, and a counter would go backwards.
	now := h.clock()
	prev := c.state
	c.ticks[prev] += now - c.since
	c.since = now
	c.state = state
	c.seq.Add(1)
	return prev
}

// Times has one field per state, in the order of the states.
var _ [unsafe.Sizeof(Times{})]byte = [numStates * 8]byte{}

// readTimes fills t with the times of c, including the current state. It retries
// while the owning core switches states.
func readTimes[H hardware](h H, c *coreState, t *Times, tickNS uint64) {
	// Copy the ticks directly into t, because a second copy takes 1 µs.
	ticks := (*[numStates]uint64)(unsafe.Pointer(t))
	for {
		mask := h.disable()
		seq := c.seq.Load()
		*ticks = c.ticks
		ticks[c.state] += h.clock() - c.since
		// Unlike a load, a read-modify-write keeps the reads above before it.
		ok := seq&1 == 0 && c.seq.Add(0) == seq
		h.restore(mask)
		if ok {
			break
		}
	}
	for i := range ticks {
		ticks[i] *= tickNS
	}
}
