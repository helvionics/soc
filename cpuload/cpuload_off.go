//go:build !(cpuload && platform.cpuload && !qemu && (scheduler.tasks || scheduler.cores))

package cpuload

// Enabled reports whether this build measures CPU load. When it is false,
// Read returns zeros and SetWorkload does nothing.
const Enabled = false

// Read fills s with zeros, because this build does not measure CPU load.
func Read(s *Snapshot) { *s = Snapshot{} }

// SetWorkload does nothing and returns 0, because this build does not measure
// CPU load.
func SetWorkload(w Workload) Workload { return 0 }
