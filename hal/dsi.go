package hal

// VideoTimings configures a display controller's timing generator.
type VideoTimings struct {
	PCLK        uint32 // Pixel clock frequency (Hz)
	HActive     uint16 // Active horizontal resolution (pixels)
	HFrontPorch uint16 // Horizontal front porch (cycles/pixels)
	HSyncWidth  uint16 // Horizontal sync pulse width
	HBackPorch  uint16 // Horizontal back porch
	VActive     uint16 // Active vertical resolution (lines)
	VFrontPorch uint16 // Vertical front porch (lines)
	VSyncWidth  uint16 // Vertical sync pulse width
	VBackPorch  uint16 // Vertical back porch
}

// PixelFormat defines the RGB pixel encoding on the display bus.
type PixelFormat uint8

const (
	PixelFormatRGB565 PixelFormat = iota // 16-bit RGB565 (DSI Data Type 0x0E)
	PixelFormatRGB888                    // 24-bit RGB888 (DSI Data Type 0x3E)
)

// DSIController handles MIPI DSI Control / Command Mode (panel configuration).
type DSIController interface {
	// WriteShort sends a 4-byte MIPI DSI Short Packet (header only, no payload).
	WriteShort(dt uint8, data0, data1 uint8) error

	// WriteLong sends a MIPI DSI Long Packet with a payload buffer.
	WriteLong(dt uint8, payload []byte) error

	// ReadShort sends a read request with two parameter bytes, and returns the
	// first two bytes of the response.
	ReadShort(dt uint8, data0, data1 uint8) (data [2]byte, err error)
}

// DSIStreamer handles continuous video pipeline and framebuffer streaming.
type DSIStreamer interface {
	// StartVideo starts continuous DMA transmission of the active framebuffer.
	StartVideo() error

	// StopVideo halts video packet generation (e.g., prior to panel sleep mode).
	StopVideo() error

	// SetFramebuffer assigns the primary buffer for continuous DMA reading.
	// Must be called prior to StartVideo().
	SetFramebuffer(primary []byte) error

	// SwapFramebuffer queues a new buffer address for the DMA engine and
	// blocks until the next V-Blanking interval.
	SwapFramebuffer(next []byte) error
}

// LittleEndianStreamer is an optional interface of a DSIStreamer. Pixels are
// big-endian without it: RGB565 high byte first, RGB888 red first.
type LittleEndianStreamer interface {
	// LittleEndianPixels reports whether the hardware reads the lowest byte of
	// a pixel first: RGB565 low byte first, RGB888 blue first.
	LittleEndianPixels() bool
}
