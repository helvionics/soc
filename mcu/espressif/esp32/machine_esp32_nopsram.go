//go:build soc.esp32 && !machine.psram

package esp32

var errPinUsedByPSRAM error

func psramPin(p Pin) bool {
	return false
}
