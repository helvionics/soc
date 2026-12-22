//go:build soc.stm32

package stm32

import (
	"errors"
	"runtime"
)

var (
	errNotSupported = errors.New("stm32: not supported on this chip")
	hseBypass       bool
	xtalHz          uint32 = 8_000_000
)

// SetHSEBypass configures whether HSE runs in bypass mode (external clock).
// Must be called from platformInit0 before InitPlatform0.
//
//go:noheap
func SetHSEBypass(bypass bool) { hseBypass = bypass }

// SetXtalHz sets the board's HSE crystal frequency in Hz (e.g. 8_000_000, 12_000_000, 16_000_000, 25_000_000).
// Must be called from platformInit0 before InitPlatform0.
//
//go:noheap
func SetXtalHz(hz uint32) { xtalHz = hz }

func gosched() { runtime.Gosched() }
