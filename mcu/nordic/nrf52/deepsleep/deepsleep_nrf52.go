//go:build soc.nrf52832

package deepsleep

import (
	nrf "go.helvionics.tech/soc/mcu/nordic/nrf52/reg"
	machine "go.helvionics.tech/soc/mcu/nordic/nrf52"
)

const pinCount = 32

func gpioPort(pin machine.Pin) (*nrf.GPIO_Type, uint32) {
	return nrf.P0, uint32(pin)
}
