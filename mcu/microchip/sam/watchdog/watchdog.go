//go:build soc.sam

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
