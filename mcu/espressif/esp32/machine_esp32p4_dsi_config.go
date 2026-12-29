//go:build soc.esp32p4

package esp32

import (
	"errors"

	"go.helvionics.tech/soc/hal"
)

// Clock, timing and packet calculations of the ESP32-P4 DSI driver. This file
// touches no registers, so that //embedded/soc:test can test it on the host.

var (
	ErrDSIBadBitRate    = errors.New("dsi: lane bit rate must be in 80..1500 Mbps")
	ErrDSIBadPixelClock = errors.New("dsi: pixel clock must be in 156250..240000000 Hz")
)

const (
	dsiPLLRefHz    = 20_000_000 // 40 MHz XTAL / 2.
	dsiMaxEscapeHz = 20_000_000 // MIPI limit of the low-power escape clock.

	// PERI_CLK_CTRL03.MIPI_DSI_DPICLK_SRC_SEL, verified on ESP32-P4 rev 1.
	dpiClkXTAL = 0
	dpiClk240M = 1
	dpiClk160M = 2
)

// dphyPLL holds the D-PHY PLL settings for one lane bit rate.
type dphyPLL struct {
	n             uint32 // Input divider.
	m             uint32 // Feedback multiplier.
	hsFreqRange   uint8
	vcoControl    uint8
	laneByteClkHz uint32
}

// dphyFreqRanges is the Synopsys D-PHY hsfreqrange table.
var dphyFreqRanges = [...]struct {
	maxMbps uint16
	code    uint8
}{
	{90, 0x00}, {100, 0x10}, {110, 0x20}, {125, 0x01}, {140, 0x11},
	{150, 0x21}, {160, 0x02}, {175, 0x12}, {190, 0x22}, {205, 0x03},
	{220, 0x13}, {235, 0x23}, {250, 0x04}, {275, 0x14}, {300, 0x25},
	{325, 0x35}, {350, 0x05}, {400, 0x26}, {450, 0x37}, {500, 0x08},
	{550, 0x18}, {600, 0x29}, {650, 0x39}, {700, 0x0A}, {750, 0x1A},
	{800, 0x2A}, {850, 0x3A}, {900, 0x0B}, {950, 0x1B}, {1000, 0x2B},
	{1050, 0x3B}, {1100, 0x0C}, {1150, 0x1C}, {1200, 0x2C}, {1250, 0x3C},
	{1300, 0x0D}, {1350, 0x1D}, {1400, 0x2E}, {1450, 0x3E}, {1500, 0x0F},
}

// dphyVCORanges maps the lane bit rate to the PLL VCO control byte.
var dphyVCORanges = [...]struct {
	maxMbps uint16
	control uint8
}{
	{110, 0x3F}, {150, 0x39}, {200, 0x2F}, {300, 0x29}, {450, 0x1F},
	{600, 0x19}, {900, 0x0F}, {1200, 0x09}, {1500, 0x03},
}

// dphyPLLFor returns the PLL settings closest to the lane bit rate.
func dphyPLLFor(mbps uint32) (dphyPLL, error) {
	if mbps < 80 || mbps > 1500 {
		return dphyPLL{}, ErrDSIBadBitRate
	}
	var pll dphyPLL
	for _, r := range dphyFreqRanges {
		if mbps <= uint32(r.maxMbps) {
			pll.hsFreqRange = r.code
			break
		}
	}
	for _, r := range dphyVCORanges {
		if mbps <= uint32(r.maxMbps) {
			pll.vcoControl = r.control
			break
		}
	}

	// The PLL compares at dsiPLLRefHz / n, which must be in 2..8 MHz. The
	// smallest n wins a tie, because a faster comparison has less jitter.
	target := mbps * 1_000_000
	best := ^uint32(0)
	for n := uint32(3); n <= 10; n++ {
		m := (target + dsiPLLRefHz/n/2) / (dsiPLLRefHz / n)
		actual := uint32(uint64(dsiPLLRefHz) * uint64(m) / uint64(n))
		if diff := absDiff(actual, target); diff < best {
			best = diff
			pll.n, pll.m, pll.laneByteClkHz = n, m, actual/8
		}
	}
	return pll, nil
}

// dpiClock holds the pixel clock source and divider.
type dpiClock struct {
	source uint32
	div    uint32
	hz     uint32
}

// dpiClockFor returns the source and integer divider closest to hz. The crystal
// wins a tie, because it needs no PLL.
func dpiClockFor(hz uint32) (dpiClock, error) {
	if hz < 40_000_000/256 || hz > 240_000_000 {
		return dpiClock{}, ErrDSIBadPixelClock
	}
	var clk dpiClock
	best := ^uint32(0)
	for _, s := range [...]struct{ source, hz uint32 }{
		{dpiClkXTAL, 40_000_000},
		{dpiClk240M, 240_000_000},
		{dpiClk160M, 160_000_000},
	} {
		div := min(max((s.hz+hz/2)/hz, 1), 256)
		if diff := absDiff(s.hz/div, hz); diff < best {
			best = diff
			clk = dpiClock{source: s.source, div: div, hz: s.hz / div}
		}
	}
	return clk, nil
}

func absDiff(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}

// dsiEscapeDiv returns the divider that keeps the escape clock in its limit.
func dsiEscapeDiv(laneByteClkHz uint32) uint32 {
	return max((laneByteClkHz+dsiMaxEscapeHz-1)/dsiMaxEscapeHz, 2)
}

// dsiByteClocks converts pixel clocks to lane byte clocks, rounded up.
func dsiByteClocks(pixels, pixelHz, laneByteClkHz uint32) uint32 {
	return uint32((uint64(pixels)*uint64(laneByteClkHz) + uint64(pixelHz) - 1) / uint64(pixelHz))
}

// dsiFormat returns the bridge pixel type, the host color coding and the bytes
// per pixel.
func dsiFormat(f hal.PixelFormat) (pixelType, colorCoding, bytesPerPixel uint32) {
	if f == hal.PixelFormatRGB888 {
		return 0, 5, 3
	}
	return 2, 0, 2
}

// dsiPacketHeader returns the GEN_HDR word of a packet on virtual channel 0.
func dsiPacketHeader(dt, data0, data1 uint8) uint32 {
	return uint32(dt&0x3F) | uint32(data0)<<8 | uint32(data1)<<16
}

// dsiPayloadWord packs up to 4 payload bytes, first byte lowest.
func dsiPayloadWord(b []byte) uint32 {
	var w uint32
	for i, v := range b[:min(len(b), 4)] {
		w |= uint32(v) << (8 * i)
	}
	return w
}
