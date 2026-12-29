//go:build soc.esp32p4

package esp32

import (
	"testing"

	"go.helvionics.tech/soc/hal"
)

func TestDPHYPLLFor(t *testing.T) {
	for _, mbps := range []uint32{79, 1501} {
		if _, err := dphyPLLFor(mbps); err != ErrDSIBadBitRate {
			t.Errorf("dphyPLLFor(%d) error = %v, want ErrDSIBadBitRate", mbps, err)
		}
	}
	for _, tc := range []struct {
		mbps         uint32
		freq, vco    uint8
		wantN, wantM uint32
	}{
		{80, 0x00, 0x3F, 3, 12},
		{500, 0x08, 0x19, 3, 75},
		{720, 0x1A, 0x0F, 3, 108},
		{800, 0x2A, 0x0F, 3, 120},
		{1000, 0x2B, 0x09, 3, 150},
		{1500, 0x0F, 0x03, 3, 225},
	} {
		pll, err := dphyPLLFor(tc.mbps)
		if err != nil {
			t.Fatalf("dphyPLLFor(%d): %v", tc.mbps, err)
		}
		if pll.hsFreqRange != tc.freq || pll.vcoControl != tc.vco || pll.n != tc.wantN || pll.m != tc.wantM {
			t.Errorf("dphyPLLFor(%d) = %+v, want %+v", tc.mbps, pll, tc)
		}
	}
	for mbps := uint32(80); mbps <= 1500; mbps++ {
		pll, err := dphyPLLFor(mbps)
		if err != nil {
			t.Fatalf("dphyPLLFor(%d): %v", mbps, err)
		}
		if absDiff(pll.laneByteClkHz*8, mbps*1_000_000) > 1_000_000 {
			t.Errorf("dphyPLLFor(%d) runs at %d byte/s", mbps, pll.laneByteClkHz)
		}
	}
}

func TestDPIClockFor(t *testing.T) {
	for _, hz := range []uint32{0, 240_000_001} {
		if _, err := dpiClockFor(hz); err != ErrDSIBadPixelClock {
			t.Errorf("dpiClockFor(%d) error = %v, want ErrDSIBadPixelClock", hz, err)
		}
	}
	for _, tc := range []struct {
		hz   uint32
		want dpiClock
	}{
		{30_000_000, dpiClock{dpiClk240M, 8, 30_000_000}},
		{40_000_000, dpiClock{dpiClkXTAL, 1, 40_000_000}},
		{26_666_667, dpiClock{dpiClk240M, 9, 26_666_666}},
	} {
		if got, err := dpiClockFor(tc.hz); err != nil || got != tc.want {
			t.Errorf("dpiClockFor(%d) = %+v, %v, want %+v", tc.hz, got, err, tc.want)
		}
	}
}

func TestDSITimingAndFormat(t *testing.T) {
	if got := dsiEscapeDiv(90_000_000); got != 5 {
		t.Errorf("dsiEscapeDiv(90 MHz) = %d, want 5", got)
	}
	if got := dsiEscapeDiv(10_000_000); got != 2 {
		t.Errorf("dsiEscapeDiv(10 MHz) = %d, want 2", got)
	}
	// A line of 928 pixels at 30 MHz lasts 2784 byte clocks of 90 MHz.
	if got := dsiByteClocks(928, 30_000_000, 90_000_000); got != 2784 {
		t.Errorf("dsiByteClocks = %d, want 2784", got)
	}
	if pt, cc, bpp := dsiFormat(hal.PixelFormatRGB565); pt != 2 || cc != 0 || bpp != 2 {
		t.Errorf("dsiFormat(RGB565) = %d, %d, %d", pt, cc, bpp)
	}
	if pt, cc, bpp := dsiFormat(hal.PixelFormatRGB888); pt != 0 || cc != 5 || bpp != 3 {
		t.Errorf("dsiFormat(RGB888) = %d, %d, %d", pt, cc, bpp)
	}
}

func TestDSIPacket(t *testing.T) {
	if got := dsiPacketHeader(0x29, 0x06, 0x01); got != 0x010629 {
		t.Errorf("dsiPacketHeader = %#x, want 0x010629", got)
	}
	if got := dsiPayloadWord([]byte{0x10, 0x02, 0x03, 0x00, 0xFF}); got != 0x00030210 {
		t.Errorf("dsiPayloadWord(5 bytes) = %#x, want 0x00030210", got)
	}
	if got := dsiPayloadWord([]byte{0xAA, 0xBB}); got != 0xBBAA {
		t.Errorf("dsiPayloadWord(2 bytes) = %#x, want 0xBBAA", got)
	}
}
