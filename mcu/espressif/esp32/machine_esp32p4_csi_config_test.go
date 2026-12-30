//go:build soc.esp32p4

package esp32

import (
	"testing"

	"go.helvionics.tech/soc/hal"
)

func TestCSIPHYHSFreqRange(t *testing.T) {
	tests := []struct {
		mbps uint32
		want uint8
	}{
		{90, 0x00},
		{99, 0x00},
		{100, 0x10},
		{400, 0x25},
		{449, 0x25},
		{450, 0x06},
		{800, 0x19},
		{1000, 0x1A},
		{1450, 0x2C},
		{1500, 0x2C},
	}
	for _, tc := range tests {
		got, err := csiPHYHSFreqRange(tc.mbps)
		if err != nil {
			t.Fatalf("csiPHYHSFreqRange(%d) returned error: %v", tc.mbps, err)
		}
		if got != tc.want {
			t.Errorf("csiPHYHSFreqRange(%d) = 0x%02x, want 0x%02x", tc.mbps, got, tc.want)
		}
	}
	for _, bad := range []uint32{0, 89, 1501} {
		if _, err := csiPHYHSFreqRange(bad); err == nil {
			t.Errorf("csiPHYHSFreqRange(%d) succeeded, want error", bad)
		}
	}
}

func TestISPClockFor(t *testing.T) {
	tests := []struct {
		hz      uint32
		wantSrc uint32
		wantDiv uint32
		wantHz  uint32
	}{
		{40_000_000, ispClkXTAL, 1, 40_000_000},
		{120_000_000, ispClk240M, 2, 120_000_000},
		{80_000_000, ispClk240M, 3, 80_000_000},
		{160_000_000, ispClk160M, 1, 160_000_000},
		{240_000_000, ispClk240M, 1, 240_000_000},
	}
	for _, tc := range tests {
		got, err := ispClockFor(tc.hz)
		if err != nil {
			t.Fatalf("ispClockFor(%d) returned error: %v", tc.hz, err)
		}
		if got.source != tc.wantSrc || got.div != tc.wantDiv || got.hz != tc.wantHz {
			t.Errorf("ispClockFor(%d) = %+v, want {src:%d div:%d hz:%d}", tc.hz, got, tc.wantSrc, tc.wantDiv, tc.wantHz)
		}
	}
	for _, bad := range []uint32{0, 100_000, 250_000_000} {
		if _, err := ispClockFor(bad); err == nil {
			t.Errorf("ispClockFor(%d) succeeded, want error", bad)
		}
	}
}

func TestISPFormats(t *testing.T) {
	inTests := []struct {
		f        hal.CameraFormat
		wantType uint32
		wantBpp  uint32
	}{
		{hal.CameraFormatRAW8, 0, 8},
		{hal.CameraFormatRAW10, 1, 10},
		{hal.CameraFormatRAW12, 2, 12},
	}
	for _, tc := range inTests {
		dt, bpp, err := ispInputFormat(tc.f)
		if err != nil {
			t.Fatalf("ispInputFormat(%d) error: %v", tc.f, err)
		}
		if dt != tc.wantType || bpp != tc.wantBpp {
			t.Errorf("ispInputFormat(%d) = (%d, %d), want (%d, %d)", tc.f, dt, bpp, tc.wantType, tc.wantBpp)
		}
	}
	if _, _, err := ispInputFormat(hal.CameraFormatRGB565); err == nil {
		t.Error("ispInputFormat(RGB565) succeeded, want error")
	}

	outRGB565, err := ispOutputFormatFor(hal.CameraFormatRGB565)
	if err != nil {
		t.Fatalf("ispOutputFormatFor(RGB565) error: %v", err)
	}
	if outRGB565.outType != 4 || !outRGB565.demosaic || !outRGB565.rgb2yuv || !outRGB565.yuv2rgb || outRGB565.bpp != 16 {
		t.Errorf("ispOutputFormatFor(RGB565) = %+v", outRGB565)
	}

	outRGB888, err := ispOutputFormatFor(hal.CameraFormatRGB888)
	if err != nil {
		t.Fatalf("ispOutputFormatFor(RGB888) error: %v", err)
	}
	if outRGB888.outType != 2 || !outRGB888.demosaic || !outRGB888.rgb2yuv || !outRGB888.yuv2rgb || outRGB888.bpp != 24 {
		t.Errorf("ispOutputFormatFor(RGB888) = %+v", outRGB888)
	}

	outYUV422, err := ispOutputFormatFor(hal.CameraFormatYUV422)
	if err != nil {
		t.Fatalf("ispOutputFormatFor(YUV422) error: %v", err)
	}
	if outYUV422.outType != 1 || !outYUV422.demosaic || !outYUV422.rgb2yuv || outYUV422.yuv2rgb || outYUV422.bpp != 16 {
		t.Errorf("ispOutputFormatFor(YUV422) = %+v", outYUV422)
	}

	outRAW8, err := ispOutputFormatFor(hal.CameraFormatRAW8)
	if err != nil {
		t.Fatalf("ispOutputFormatFor(RAW8) error: %v", err)
	}
	if outRAW8.outType != 0 || outRAW8.demosaic || outRAW8.rgb2yuv || outRAW8.yuv2rgb || outRAW8.bpp != 8 {
		t.Errorf("ispOutputFormatFor(RAW8) = %+v", outRAW8)
	}

	if _, err := ispOutputFormatFor(hal.CameraFormatRAW10); err == nil {
		t.Error("ispOutputFormatFor(RAW10) succeeded, want error")
	}
}

func TestCSIFrameGeometry(t *testing.T) {
	bytes, words, err := csiFrameGeometry(800, 640, 8, 16)
	if err != nil {
		t.Fatalf("csiFrameGeometry(800, 640, 8, 16) error: %v", err)
	}
	if bytes != 800*640*2 || words != (800*640*2)/8 {
		t.Errorf("csiFrameGeometry = (%d, %d), want (%d, %d)", bytes, words, 800*640*2, (800*640*2)/8)
	}

	if _, _, err := csiFrameGeometry(0, 640, 8, 16); err == nil {
		t.Error("width=0 succeeded, want error")
	}
	if _, _, err := csiFrameGeometry(1921, 1080, 8, 16); err == nil {
		t.Error("width=1921 succeeded, want error")
	}
	if _, _, err := csiFrameGeometry(3, 3, 8, 16); err == nil {
		t.Error("unaligned frame size succeeded, want error")
	}
}
