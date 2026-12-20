//go:build soc.nrf52832 || soc.nrf52833 || soc.nrf52840

package reg

// IsSoftDeviceEnabled returns false, this target has no SoftDevice.
func IsSoftDeviceEnabled() bool { return false }

func SDClockHFCLKRequest() error                  { return nil }
func SDClockHFCLKIsRunning(running *uint32) error { return nil }
func SDClockHFCLKRelease() error                  { return nil }
func SDPowerRAMPowerSet(uint8, uint32) error      { return nil }
func SDPowerSystemOff() error                     { return nil }
