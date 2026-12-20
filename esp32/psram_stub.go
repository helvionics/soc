//go:build !(soc.esp32s3 && soc.psram)

package esp32

//go:noheap
func startPSRAM() {}

func checkPSRAM() {}

// PSRAM returns nil when external PSRAM is not enabled on this target.
func PSRAM() []byte { return nil }
