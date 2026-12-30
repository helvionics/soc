//go:build soc.esp32p4

package esp32

import (
	"errors"

	"go.helvionics.tech/soc/hal"
)

// Clock, D-PHY RX frequency-range, and ISP format calculations for the ESP32-P4
// MIPI CSI-2 and ISP driver. This file touches no registers so //embedded/soc:test
// can test it on the host.

var (
	ErrCSIBadBitRate      = errors.New("csi: lane bit rate must be in 90..1500 Mbps")
	ErrCSIBadDimensions   = errors.New("csi: frame dimensions out of range (max 1920x1080)")
	ErrCSIBadInputFormat  = errors.New("csi: input format must be RAW8, RAW10, or RAW12")
	ErrCSIBadOutputFormat = errors.New("csi: unsupported output format")
	ErrCSIBadISPClock     = errors.New("csi: ISP clock must be in 156250..240000000 Hz")
	ErrCSIBadFrameSize    = errors.New("csi: frame byte size must be a multiple of 8")
)

const (
	csiMaxWidth  = 1920
	csiMaxHeight = 1080

	// PERI_CLK_CTRL25.ISP_CLK_SRC_SEL encodings from ESP-IDF isp_ll.h.
	ispClkXTAL = 0 // 40 MHz
	ispClk160M = 1 // 160 MHz (SPLL)
	ispClk240M = 2 // 240 MHz (SPLL)

	// ISP_CNTL.ISP_DATA_TYPE encodings from ESP-IDF isp_ll.h.
	ispInRAW8  = 0
	ispInRAW10 = 1
	ispInRAW12 = 2

	// ISP_CNTL.ISP_OUT_TYPE encodings from ESP-IDF isp_ll.h.
	ispOutRAW8   = 0
	ispOutYUV422 = 1
	ispOutRGB888 = 2
	ispOutRGB565 = 4
)

// csiPHYFreqRanges is the ESP32-P4 MIPI CSI D-PHY RX hsfreqrange lookup table
// from ESP-IDF soc/esp32p4/mipi_csi_periph.c (soc_mipi_csi_phy_pll_ranges).
var csiPHYFreqRanges = [...]struct {
	minMbps uint16
	maxMbps uint16
	code    uint8
}{
	{90, 99, 0x00}, {100, 109, 0x10}, {110, 129, 0x20}, {130, 139, 0x01},
	{140, 149, 0x11}, {150, 169, 0x21}, {170, 179, 0x02}, {180, 199, 0x12},
	{200, 219, 0x22}, {220, 239, 0x03}, {240, 249, 0x13}, {250, 269, 0x23},
	{270, 299, 0x04}, {300, 329, 0x14}, {330, 359, 0x05}, {360, 399, 0x15},
	{400, 449, 0x25}, {450, 499, 0x06}, {500, 549, 0x16}, {550, 599, 0x07},
	{600, 649, 0x17}, {650, 699, 0x08}, {700, 749, 0x18}, {750, 799, 0x09},
	{800, 849, 0x19}, {850, 899, 0x29}, {900, 949, 0x39}, {950, 999, 0x0A},
	{1000, 1049, 0x1A}, {1050, 1099, 0x2A}, {1100, 1149, 0x3A}, {1150, 1199, 0x0B},
	{1200, 1249, 0x1B}, {1250, 1299, 0x2B}, {1300, 1349, 0x3B}, {1350, 1399, 0x0C},
	{1400, 1449, 0x1C}, {1450, 1500, 0x2C},
}

// csiPHYHSFreqRange returns the CSI D-PHY RX hsfreqrange code for mbps.
func csiPHYHSFreqRange(mbps uint32) (uint8, error) {
	if mbps < 90 || mbps > 1500 {
		return 0, ErrCSIBadBitRate
	}
	for _, r := range csiPHYFreqRanges {
		if mbps >= uint32(r.minMbps) && mbps <= uint32(r.maxMbps) {
			return r.code, nil
		}
	}
	return 0, ErrCSIBadBitRate
}

// ispClock holds the selected ISP clock source, integer divider, and actual rate.
type ispClock struct {
	source uint32
	div    uint32
	hz     uint32
}

// ispClockFor returns the ISP clock source and integer divider closest to hz.
// XTAL wins ties because it needs no PLL.
func ispClockFor(hz uint32) (ispClock, error) {
	if hz < 40_000_000/256 || hz > 240_000_000 {
		return ispClock{}, ErrCSIBadISPClock
	}
	var clk ispClock
	best := ^uint32(0)
	for _, s := range [...]struct{ source, hz uint32 }{
		{ispClkXTAL, 40_000_000},
		{ispClk240M, 240_000_000},
		{ispClk160M, 160_000_000},
	} {
		div := min(max((s.hz+hz/2)/hz, 1), 256)
		actual := s.hz / div
		var diff uint32
		if actual > hz {
			diff = actual - hz
		} else {
			diff = hz - actual
		}
		if diff < best {
			best = diff
			clk = ispClock{source: s.source, div: div, hz: actual}
		}
	}
	return clk, nil
}

// ispInputFormat maps a raw camera format to ISP_CNTL.ISP_DATA_TYPE and input bits per pixel.
func ispInputFormat(f hal.CameraFormat) (dataType uint32, bpp uint32, err error) {
	switch f {
	case hal.CameraFormatRAW8:
		return ispInRAW8, 8, nil
	case hal.CameraFormatRAW10:
		return ispInRAW10, 10, nil
	case hal.CameraFormatRAW12:
		return ispInRAW12, 12, nil
	default:
		return 0, 0, ErrCSIBadInputFormat
	}
}

// ispOutputFormat holds the ISP output format register encodings and output pixel width.
type ispOutputFormat struct {
	outType  uint32
	demosaic bool
	rgb2yuv  bool
	yuv2rgb  bool
	bpp      uint32 // Output bits per pixel.
}

// ispOutputFormatFor maps a target camera output format to ISP register settings.
func ispOutputFormatFor(f hal.CameraFormat) (ispOutputFormat, error) {
	switch f {
	case hal.CameraFormatRAW8:
		return ispOutputFormat{outType: ispOutRAW8, bpp: 8}, nil
	case hal.CameraFormatYUV422:
		return ispOutputFormat{outType: ispOutYUV422, demosaic: true, rgb2yuv: true, bpp: 16}, nil
	case hal.CameraFormatRGB888:
		return ispOutputFormat{outType: ispOutRGB888, demosaic: true, rgb2yuv: true, yuv2rgb: true, bpp: 24}, nil
	case hal.CameraFormatRGB565:
		return ispOutputFormat{outType: ispOutRGB565, demosaic: true, rgb2yuv: true, yuv2rgb: true, bpp: 16}, nil
	default:
		return ispOutputFormat{}, ErrCSIBadOutputFormat
	}
}

// csiFrameGeometry validates dimensions and computes the output frame byte size
// and 64-bit DMA transfer word count.
func csiFrameGeometry(width, height uint16, inBpp, outBpp uint32) (frameBytes, transferWords uint32, err error) {
	if width == 0 || height == 0 || width > csiMaxWidth || height > csiMaxHeight {
		return 0, 0, ErrCSIBadDimensions
	}
	outBits := uint64(width) * uint64(height) * uint64(outBpp)
	if outBits%64 != 0 {
		return 0, 0, ErrCSIBadFrameSize
	}
	inBits := uint64(width) * uint64(height) * uint64(inBpp)
	if inBits%64 != 0 {
		return 0, 0, ErrCSIBadFrameSize
	}
	return uint32(outBits / 8), uint32(outBits / 64), nil
}
