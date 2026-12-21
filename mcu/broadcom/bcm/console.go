//go:build soc.bcm

package bcm

import "go.helvionics.tech/soc/internal/console"

var serial Console

// DefaultSerial returns the active serial console selected by -serial={uart,none}.
func DefaultSerial() Console {
	if serial == nil {
		return console.Null{}
	}
	return serial
}
