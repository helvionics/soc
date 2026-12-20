//go:build soc.rp2040 || soc.rp2350

package rp2

import "github.com/helvionics/soc/hal"

type halWatchdog struct{}

func (halWatchdog) Configure(timeoutMillis uint32) error {
	return Watchdog.Configure(WatchdogConfig{TimeoutMillis: timeoutMillis})
}

func (halWatchdog) Start()             { Watchdog.Start() }
func (halWatchdog) Update()            { Watchdog.Update() }
func (halWatchdog) MaxTimeout() uint32 { return WatchdogMaxTimeout }

// HALWatchdog returns the chip-agnostic hal.Watchdog adapter.
func HALWatchdog() hal.Watchdog { return halWatchdog{} }
