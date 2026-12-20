//go:build soc.nrf52832 || soc.nrf52833 || soc.nrf52840

package nrf52

type PDMConfig struct {
	Stereo bool
	DIN    Pin
	CLK    Pin
}
