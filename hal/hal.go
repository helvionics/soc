// Package hal defines chip-agnostic hardware interfaces shared across
// out-of-tree SoC and board packages.
package hal

import "time"

// Console is a serial console (USB CDC, UART, or no-op).
type Console interface {
	WriteByte(c byte) error
	Write(data []byte) (int, error)
	ReadByte() (byte, error)
	Buffered() int
}

// InputPin is a digital input pin (such as a user button).
type InputPin interface {
	Get() bool
}

// OutputPin is a configured digital output pin.
type OutputPin interface {
	Set(value bool)
	High()
	Low()
}

// BlockDevice is a raw storage device, such as on-chip flash or a RAM disk.
type BlockDevice interface {
	ReadAt(p []byte, off int64) (n int, err error)
	WriteAt(p []byte, off int64) (n int, err error)
	Size() int64
	WriteBlockSize() int64
	EraseBlockSize() int64
	EraseBlocks(start, len int64) error
}

// I2C is a configured I2C master bus.
type I2C interface {
	Tx(addr uint16, w, r []byte) error
}

// SPI is a configured SPI master bus.
type SPI interface {
	Tx(w, r []byte) error
}

// SPIDevice represents one peripheral on a (possibly shared) SPI bus,
// encapsulating bus serialization, device clock/mode settings, and chip-select
// assertion (whether GPIO-driven or hardware-managed by the SPI controller).
type SPIDevice interface {
	SPI
	// Begin acquires the bus, applies device settings, asserts CS, and returns
	// the raw bus for multi-Tx sequences. Call End when finished.
	Begin() SPI
	// End deasserts CS and releases the bus acquired by Begin.
	End()
}

// Watchdog is a hardware watchdog timer.
type Watchdog interface {
	Configure(timeoutMillis uint32) error
	Start()
	Update()
	MaxTimeout() uint32
}

// DeepSleep powers the chip down until a timer or pin wakes it.
type DeepSleep interface {
	WakeAfter(d time.Duration) error
	WakeOnPin(level bool) error
	Sleep() error
	ReadRetained(i int) uint32
	WriteRetained(i int, value uint32)
}

// ResetCause describes why the chip last reset.
type ResetCause uint8

const (
	ResetUnknown ResetCause = iota
	ResetPowerOn
	ResetSoftware
	ResetWatchdog
	ResetBrownout
	ResetDeepSleep
	ResetDebug
	ResetExternal
	ResetOther
)

// String returns a short human-readable name for the reset cause.
func (c ResetCause) String() string {
	switch c {
	case ResetPowerOn:
		return "power on"
	case ResetSoftware:
		return "software"
	case ResetWatchdog:
		return "watchdog"
	case ResetBrownout:
		return "brownout"
	case ResetDeepSleep:
		return "deep sleep"
	case ResetDebug:
		return "debug"
	case ResetExternal:
		return "external"
	case ResetOther:
		return "other"
	default:
		return "unknown"
	}
}
