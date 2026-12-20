//go:build soc.nrf52833 || soc.nrf52840

package watchdog

import "github.com/helvionics/soc/hal"

type halWatchdog struct{}

func (halWatchdog) Configure(timeoutMillis uint32) error {
	return Configure(Config{TimeoutMillis: timeoutMillis})
}

func (halWatchdog) Start()             { _ = Start() }
func (halWatchdog) Update()            { Update() }
func (halWatchdog) MaxTimeout() uint32 { return MaxTimeout }

// HAL returns the chip-agnostic hal.Watchdog adapter.
func HAL() hal.Watchdog { return halWatchdog{} }
