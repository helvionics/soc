//go:build soc.esp32 || soc.esp32c3 || soc.esp32c6 || soc.esp32s3

package esp32

//export software_reset
func cpuReset()
