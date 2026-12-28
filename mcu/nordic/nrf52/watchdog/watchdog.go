//go:build soc.nrf52833 || soc.nrf52840

// Package watchdog provides access to the hardware watchdog timer.
package watchdog

type Config struct {
	TimeoutMillis uint32
}

// Configure the watchdog. A timeout above MaxTimeout is rounded down.
//
// This function should not be called after the watchdog is started and on
// some platforms attempting to reconfigure after starting the watchdog
// is explicitly forbidden / will not work.
func Configure(config Config) error {
	return configure(min(config.TimeoutMillis, MaxTimeout))
}

var (
	_ func() error = Start
	_ func()       = Update
)
