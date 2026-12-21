//go:build soc.bcm && serial.none

package bcm

import (
	_ "unsafe"

	"go.helvionics.tech/soc/internal/console"
)

// InitConsole sets a null console when -serial=none is selected.
func InitConsole(u *UART) {
	serial = console.Null{}
}

//go:linkname putchar runtime.putchar
func putchar(c byte) {}

//go:linkname getchar runtime.getchar
func getchar() byte { return 0 }

//go:linkname buffered runtime.buffered
func buffered() int { return 0 }
