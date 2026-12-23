//go:build !((soc.esp32 || soc.esp32s3 || soc.esp32p4) && soc.psram)

package esp32

//go:noheap
func startPSRAM() {}

// CheckPSRAM is a no-op when external PSRAM is not enabled on this target.
func CheckPSRAM() {}

func checkPSRAM() {}

// PSRAM returns nil when external PSRAM is not enabled on this target.
func PSRAM() []byte { return nil }
