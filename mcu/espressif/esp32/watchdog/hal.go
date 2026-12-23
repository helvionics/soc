//go:build soc.esp32 || soc.esp32s3 || soc.esp32c3 || soc.esp32c5 || soc.esp32c6 || soc.esp32p4

package watchdog

import "go.helvionics.tech/soc/hal"

type halWatchdog struct{}

func (halWatchdog) Configure(timeoutMillis uint32) error {
	return Configure(Config{TimeoutMillis: timeoutMillis})
}

func (halWatchdog) Start()             { Start() }
func (halWatchdog) Update()            { Update() }
func (halWatchdog) MaxTimeout() uint32 { return MaxTimeout }

// HAL returns the chip-agnostic hal.Watchdog adapter.
func HAL() hal.Watchdog { return halWatchdog{} }
