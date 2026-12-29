//go:build soc.esp32s3 || soc.esp32p4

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

var (
	_ DSIController = (*DSI)(nil)
	_ DSIStreamer   = (*DSI)(nil)
)
