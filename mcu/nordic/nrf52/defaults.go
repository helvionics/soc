//go:build soc.nrf52832 || soc.nrf52833 || soc.nrf52840

package nrf52

import "runtime"

func gosched() { runtime.Gosched() }
