//go:build soc.sam

package sam

import (
	"errors"
	"runtime"

	"go.helvionics.tech/soc/hal/console"
)

const (
	USBCDC_DM_PIN   = PA24
	USBCDC_DP_PIN   = PA25
	resetMagicValue = 0xf01669ef
	hasScheduler    = console.HasScheduler
)

var ErrUSBBytesRead = errors.New("sam: USB read error")

func gosched() { runtime.Gosched() }

func flashInRange(off, n, size int64) bool {
	return off >= 0 && n >= 0 && off <= size && n <= size-off
}
