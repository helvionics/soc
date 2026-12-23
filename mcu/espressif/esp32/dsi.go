//go:build soc.esp32s3

package esp32

import (
	"errors"

	"go.helvionics.tech/soc/hal"
)

var (
	ErrDSINotImplemented   = errors.New("dsi: operation not implemented")
	ErrDSIFramebufferError = errors.New("dsi: framebuffer error")
)

// Re-export chip-agnostic display types from soc/hal.
type (
	VideoTimings  = hal.VideoTimings
	PixelFormat   = hal.PixelFormat
	DSIController = hal.DSIController
	DSIStreamer   = hal.DSIStreamer
)

const (
	PixelFormatRGB565 = hal.PixelFormatRGB565
	PixelFormatRGB888 = hal.PixelFormatRGB888
)

// RGBPinConfig describes the physical GPIO-to-LCD-signal wiring for RGB parallel panels.
type RGBPinConfig struct {
	DE    Pin     // LCD data enable
	VSYNC Pin     // LCD vertical sync
	HSYNC Pin     // LCD horizontal sync
	PCLK  Pin     // LCD pixel clock
	Data  [24]Pin // LCD data signals D0..D23
}

// LaneConfig configures pixel format and physical pin/lane wiring.
type LaneConfig struct {
	PixelFormat PixelFormat
	Pins        RGBPinConfig
}

var (
	_ DSIController = (*DSI)(nil)
	_ DSIStreamer   = (*DSI)(nil)
)
