//go:build soc.rp2040 || soc.rp2350

package rp2

import "runtime"

const xoscFreq = 12

func ticks() uint64 { return Ticks() }

func gosched() { runtime.Gosched() }
