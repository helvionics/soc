//go:build soc.sam && !platform.hwrng

package sam

// HALGetRNG returns an error on SAM chips without a hardware RNG.
func HALGetRNG() (uint32, error) { return 0, errNotSupported }
