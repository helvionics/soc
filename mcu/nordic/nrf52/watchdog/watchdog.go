//go:build soc.nrf52833 || soc.nrf52840

// Package watchdog provides access to the hardware watchdog timer.
package watchdog

type Config struct {
	TimeoutMillis uint32
}

var (
	_ func(Config) error = Configure
	_ func() error       = Start
	_ func()             = Update
)

const _ = MaxTimeout
