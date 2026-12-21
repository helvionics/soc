//go:build soc.rp2040

package rp2

// The watchdog counts down twice per tick, see errata RP2040-E1.
const watchdogXFactor = 2
