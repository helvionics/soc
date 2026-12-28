// Package cpuload measures how much time each CPU core spends in goroutines,
// interrupts, garbage collection, lock contention, the scheduler, and idle.
//
// Build with -tags=cpuload to enable it. It works on the ESP32 family, with
// -scheduler=tasks or -scheduler=cores. In other builds, Enabled is false, Read
// returns zeros, and the firmware does not change. A program that sets the tag
// must import this package, or the link fails on platformCPULoadSwitch.
//
// The counters only grow. To get the load of an interval, subtract two
// snapshots:
//
//	var before, after cpuload.Snapshot
//	cpuload.Read(&before)
//	time.Sleep(time.Second)
//	cpuload.Read(&after)
//	for core := range after {
//		println(core, int(after[core].Sub(before[core]).Load()*100), "%")
//	}
//
// # Limits
//
// The resolution is one tick of the runtime clock, 25 to 125 ns. A shorter state
// counts as zero or as one full tick, so short events and very short intervals
// are not reliable.
//
// Saving the registers at the start and end of an interrupt counts as the
// interrupted state, not as ISR.
//
// Each goroutine run and each interrupt costs two switches of about 1 µs. A
// program that only passes values between goroutines can run at half its speed.
//
// The results are checked on the ESP32-P4 and the ESP32-S3. The ESP32, ESP32-C3,
// ESP32-C5, ESP32-C6 and ESP32-H2 use the same code, but are not measured.
package cpuload
