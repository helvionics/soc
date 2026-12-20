//go:build !(soc.rp2350 && soc.psram)

package rp2

//go:noheap
func startPSRAM() {}

func checkPSRAM() {}

// PSRAM returns nil when external PSRAM is not enabled on this target.
func PSRAM() []byte { return nil }
