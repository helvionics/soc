//go:build scheduler.cores && !platform.cores.4 && !platform.cores.8

package cpuload

// NumCores is the number of cores that run the scheduler.
const NumCores = 2
