//go:build soc.nrf52833 || soc.nrf52840

package deepsleep

import (
	nrf "github.com/helvionics/soc/mcu/nordic/nrf52/reg"
	machine "github.com/helvionics/soc/mcu/nordic/nrf52"
)

const pinCount = 48

func gpioPort(pin machine.Pin) (*nrf.GPIO_Type, uint32) {
	if pin >= 32 {
		return nrf.P1, uint32(pin - 32)
	}
	return nrf.P0, uint32(pin)
}
