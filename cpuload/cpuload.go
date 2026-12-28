package cpuload

import "time"

// MaxWorkloads is the number of workload groups.
const MaxWorkloads = 8

// Workload is an application-defined group in [0, MaxWorkloads). Group 0 is
// the default.
type Workload uint8

// Times is cumulative time of one core. Each instant is in exactly one field.
type Times struct {
	Sched time.Duration // Scheduler, timer callbacks and startup.
	Idle  time.Duration // Waiting for an interrupt.
	Spin  time.Duration // Waiting for a runtime lock that another core holds.
	GC    time.Duration // Collecting, or stopped by a collection on another core.
	ISR   time.Duration // Interrupt handlers.

	User [MaxWorkloads]time.Duration // Goroutines, by workload group.

	// The order of the fields is the order of the states in engine.go.
}

// Snapshot has the times of every core.
type Snapshot [NumCores]Times

// Sub returns the difference of each field.
func (t Times) Sub(prev Times) Times {
	t.Sched -= prev.Sched
	t.Idle -= prev.Idle
	t.Spin -= prev.Spin
	t.GC -= prev.GC
	t.ISR -= prev.ISR
	for i := range t.User {
		t.User[i] -= prev.User[i]
	}
	return t
}

// Total returns the sum of all fields. For a difference of two snapshots, it is
// the wall time between them.
func (t Times) Total() time.Duration {
	sum := t.Sched + t.Idle + t.Spin + t.GC + t.ISR
	for _, d := range t.User {
		sum += d
	}
	return sum
}

// Load returns the part of the time that was not idle, in [0, 1]. It is 0 when
// Total is 0.
func (t Times) Load() float32 {
	total := t.Total()
	if total == 0 {
		return 0
	}
	return float32(total-t.Idle) / float32(total)
}
