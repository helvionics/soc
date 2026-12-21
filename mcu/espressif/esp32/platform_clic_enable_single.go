//go:build soc.esp32c5 || (soc.esp32p4 && !scheduler.cores)

package esp32

func enableInterruptOnCore0(num uintptr) {
	interruptEnableLocal(num)
}
