//go:build soc.esp32p4 && soc.psram

package esp32

// initPSRAM brings up the PSRAM and maps the __psram_size bytes the target
// declares.
func initPSRAM() string {
	if !machineInitPSRAM(uint32(psramDeclaredSize() / 65536)) {
		return "chip init failed"
	}
	return ""
}
