//go:build (soc.rp2040 || soc.rp2350) && !scheduler.cores

package rp2

//go:noheap
func initCoreForSMP() {}
