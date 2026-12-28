//go:build cpuload && platform.cpuload && !qemu && (scheduler.tasks || scheduler.cores)

package cpuload

import (
	"runtime/interrupt"
	_ "unsafe"
)

// Enabled reports whether this build measures CPU load. When it is false,
// Read returns zeros and SetWorkload does nothing.
const Enabled = true

// The hooks run before package initialization, so this has no initializer.
var cores [NumCores]coreState

type target struct{}

func (target) clock() uint64        { return platformTicks() }
func (target) disable() uintptr     { return uintptr(interrupt.Disable()) }
func (target) restore(mask uintptr) { interrupt.Restore(interrupt.State(mask)) }

//go:linkname platformTicks runtime.platformTicks
func platformTicks() uint64

//go:linkname platformTickNS runtime.platformTickNS
func platformTickNS() uint64

//go:linkname setWorkload runtime.cpuLoadSetWorkload
func setWorkload(w uint8) (prev uint8)

//go:linkname platformCPULoadSwitch runtime.platformCPULoadSwitch
func platformCPULoadSwitch(core uint32, state uint8) (prev uint8) {
	return switchTo(target{}, &cores[core], state)
}

// Read fills s with the time since boot, including the current state of every
// core. It does not allocate and may be called from an interrupt handler.
func Read(s *Snapshot) {
	tickNS := platformTickNS()
	for i := range cores {
		readTimes(target{}, &cores[i], &s[i], tickNS)
	}
}

// SetWorkload moves the calling goroutine to group w and returns the old
// group. Goroutines that it starts later inherit w. It panics if w is out of
// range, in an interrupt handler, or outside a goroutine.
//
// All finalizers run in one goroutine. It inherits the group of the first
// caller of runtime.SetFinalizer or runtime.AddCleanup.
func SetWorkload(w Workload) Workload {
	if w >= MaxWorkloads {
		panic("cpuload: workload out of range")
	}
	return Workload(setWorkload(uint8(w)))
}
