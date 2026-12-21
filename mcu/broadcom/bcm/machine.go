//go:build soc.bcm

package bcm

import "go.helvionics.tech/soc/hal"

// Pin is a single GPIO pin on the BCM283x (or >= 128 for VideoCore firmware expander pins).
type Pin uint8

// NoPin is a sentinel for an unassigned pin.
const NoPin = Pin(0xff)

// PinMode sets the direction and function of a pin.
type PinMode uint8

// PinConfig contains configuration for a single pin.
type PinConfig struct {
	Mode PinMode
}

// High sets this GPIO pin to high.
func (p Pin) High() { p.Set(true) }

// Low sets this GPIO pin to low.
func (p Pin) Low() { p.Set(false) }

// Toggle switches an output pin from low to high or from high to low.
func (p Pin) Toggle() { p.Set(!p.Get()) }

// UARTConfig contains configuration for a UART peripheral.
type UARTConfig struct {
	BaudRate uint32
	TX       Pin
	RX       Pin
}

// Console is the active serial console interface.
type Console = hal.Console
