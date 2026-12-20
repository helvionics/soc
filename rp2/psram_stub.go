//go:build !(soc.rp2350 && machine.psram)

package rp2

//go:noheap
func startPSRAM() {}

func checkPSRAM() {}
