//go:build soc.esp32 || (soc.esp32s3 && scheduler.cores)

package esp32

func waitForInterrupt(core uint32) {}
