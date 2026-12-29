//go:build soc.esp32s3

// ESP32-S3 RGB LCD / DSI video streamer using LCD_CAM and GDMA.

package esp32

import (
	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
	"unsafe"
)

// GPIO matrix output signal indices for LCD_CAM on ESP32-S3.
const (
	lcdSignalDE    = 150
	lcdSignalHSYNC = 151
	lcdSignalVSYNC = 152
	lcdSignalPCLK  = 154
	lcdSignalDBase = 133
)

// GDMA peripheral select for LCD_CAM on ESP32-S3.
const gdmaPeriLCDCAM = 5

// llDMADescriptor is a GDMA linked-list descriptor (up to 4092 bytes per entry).
type llDMADescriptor struct {
	flags uint32
	buf   unsafe.Pointer
	next  *llDMADescriptor
}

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

// Enough descriptors for framebuffers up to 654,720 bytes (e.g. 640x480 RGB565).
const maxLCDDMADesc = 160

// DSI implements DSIStreamer for ESP32-S3 LCD_CAM hardware.
// Instantiate explicitly (`dsi := &esp32.DSI{}`) so applications that do not
// use a display do not pay the ~2 KB DMA descriptor table footprint.
type DSI struct {
	framebuf     unsafe.Pointer
	framebufLen  uint32
	timings      VideoTimings
	pixelFormat  PixelFormat
	dmaDesc      [maxLCDDMADesc]llDMADescriptor
	dmaDescCount uint32
}

func (d *DSI) WriteShort(dt uint8, data0, data1 uint8) error {
	return ErrDSINotImplemented
}

func (d *DSI) WriteLong(dt uint8, payload []byte) error {
	return ErrDSINotImplemented
}

func (d *DSI) ReadShort(dt uint8, data0, data1 uint8) ([2]byte, error) {
	return [2]byte{}, ErrDSINotImplemented
}

// InitVideo configures LCD_CAM clocking, GPIO routing, and video timing parameters.
func (d *DSI) InitVideo(lanes LaneConfig, timings VideoTimings) error {
	d.timings = timings
	d.pixelFormat = lanes.PixelFormat
	d.initLCD()
	d.routePins(lanes)
	d.configureTimings(timings, lanes.PixelFormat)
	return nil
}

// StartVideo starts continuous DMA transmission of the configured framebuffer.
func (d *DSI) StartVideo() error {
	if d.framebuf == nil {
		return ErrDSIFramebufferError
	}
	dcacheWriteBack(uintptr(d.framebuf), uintptr(d.framebufLen))
	d.startDMA(d.framebuf, d.framebufLen)
	return nil
}

// StopVideo halts LCD_CAM video generation and stops GDMA channel 0.
func (d *DSI) StopVideo() error {
	esp.LCD_CAM.SetLCD_USER_LCD_START(0)
	esp.LCD_CAM.SetLCD_USER_LCD_ALWAYS_OUT_EN(0)
	esp.LCD_CAM.SetLCD_USER_LCD_UPDATE(1)
	esp.DMA.CH[0].OUT_LINK.Set(esp.DMA_CH_OUT_LINK_OUTLINK_STOP)
	return nil
}

// SetFramebuffer assigns the primary framebuffer for continuous DMA scanout.
// Must be called prior to StartVideo().
func (d *DSI) SetFramebuffer(primary []byte) error {
	if len(primary) == 0 {
		return ErrDSIFramebufferError
	}
	d.framebuf = unsafe.Pointer(&primary[0])
	d.framebufLen = uint32(len(primary))
	return nil
}

// SwapFramebuffer queues a new framebuffer address for the DMA engine and
// waits for the next V-Blanking interval before updating descriptors.
// If next is the already-active buffer, it flushes DCache and waits for VSYNC.
func (d *DSI) SwapFramebuffer(next []byte) error {
	if len(next) == 0 {
		return ErrDSIFramebufferError
	}
	nextPtr := unsafe.Pointer(&next[0])
	nextLen := uint32(len(next))
	sameBuf := nextPtr == d.framebuf && nextLen == d.framebufLen
	d.framebuf = nextPtr
	d.framebufLen = nextLen
	dcacheWriteBack(uintptr(d.framebuf), uintptr(d.framebufLen))
	d.waitVSync()
	if !sameBuf {
		d.updateDMABuf(d.framebuf)
	}
	return nil
}

// dcacheWriteBack flushes dirty DCache lines for buffers in external PSRAM
// (0x3C000000..0x3E000000) so GDMA reads fresh pixels.
func dcacheWriteBack(addr, size uintptr) {
	const (
		extMemStart = 0x3C000000
		extMemEnd   = 0x3E000000
		lineSize    = 32
	)
	if size == 0 || addr < extMemStart || addr >= extMemEnd {
		return
	}
	aligned := addr &^ (lineSize - 1)
	total := (addr - aligned + size + lineSize - 1) &^ (lineSize - 1)
	esp.EXTMEM.DCACHE_SYNC_ADDR.Set(uint32(aligned))
	esp.EXTMEM.DCACHE_SYNC_SIZE.Set(uint32(total))
	esp.EXTMEM.DCACHE_SYNC_CTRL.Set(esp.EXTMEM_DCACHE_SYNC_CTRL_DCACHE_WRITEBACK_ENA)
	for !esp.EXTMEM.DCACHE_SYNC_CTRL.HasBits(esp.EXTMEM_DCACHE_SYNC_CTRL_DCACHE_SYNC_DONE) {
	}
}

func (d *DSI) waitVSync() {
	esp.LCD_CAM.LC_DMA_INT_CLR.Set(esp.LCD_CAM_LC_DMA_INT_CLR_LCD_VSYNC_INT_CLR)
	for range 1_000_000 {
		if esp.LCD_CAM.GetLC_DMA_INT_RAW_LCD_VSYNC_INT_RAW() != 0 {
			return
		}
	}
}

func buildDMADescriptorFlags(n, offset uint32, eof, owner bool) uint32 {
	f := (n & 0xFFF) | ((n & 0xFFF) << 12) | ((offset & 0x3F) << 24)
	if eof {
		f |= 1 << 30
	}
	if owner {
		f |= 1 << 31
	}
	return f
}

func (d *DSI) initLCD() {
	esp.SYSTEM.SetPERIP_CLK_EN1_LCD_CAM_CLK_EN(1)
	esp.SYSTEM.SetPERIP_RST_EN1_LCD_CAM_RST(1)
	esp.SYSTEM.SetPERIP_RST_EN1_LCD_CAM_RST(0)
}

func (d *DSI) routePins(cfg LaneConfig) {
	pins := cfg.Pins
	pins.PCLK.configure(PinConfig{Mode: PinOutput}, lcdSignalPCLK)
	pins.VSYNC.configure(PinConfig{Mode: PinOutput}, lcdSignalVSYNC)
	pins.HSYNC.configure(PinConfig{Mode: PinOutput}, lcdSignalHSYNC)
	pins.DE.configure(PinConfig{Mode: PinOutput}, lcdSignalDE)

	ndata := uint32(16)
	if cfg.PixelFormat == PixelFormatRGB888 {
		ndata = 24
	}
	for i := range ndata {
		gpio := pins.Data[i]
		if gpio == NoPin {
			continue
		}
		gpio.configure(PinConfig{Mode: PinOutput}, lcdSignalDBase+i)
	}
}

func (d *DSI) configureTimings(timings VideoTimings, pixFmt PixelFormat) {
	// f_LCD_CLK = 160 MHz / CLKM_DIV_NUM = 80 MHz. DIV_A and DIV_B must be 0 for an
	// integer divider, see ESP32-S3 TRM v1.8 section 29.3.
	// f_LCD_PCLK = f_LCD_CLK / (CLKCNT_N + 1)
	pclk := timings.PCLK
	if pclk == 0 {
		pclk = 8_000_000
	}
	div := min(max(80_000_000/pclk, 1), 64)

	esp.LCD_CAM.SetLCD_CLOCK_LCD_CLK_EQU_SYSCLK(0)
	esp.LCD_CAM.SetLCD_CLOCK_LCD_CLK_SEL(3) // PLL_F160M_CLK, independent of the CPU frequency
	esp.LCD_CAM.SetLCD_CLOCK_LCD_CLKM_DIV_NUM(2)
	esp.LCD_CAM.SetLCD_CLOCK_LCD_CLKM_DIV_B(0)
	esp.LCD_CAM.SetLCD_CLOCK_LCD_CLKM_DIV_A(0)
	esp.LCD_CAM.SetLCD_CLOCK_LCD_CLKCNT_N(div - 1)
	esp.LCD_CAM.SetLCD_CLOCK_CLK_EN(1)

	hbFront := uint32(timings.HBackPorch + timings.HSyncWidth - 1)
	vaHeight := uint32(timings.VActive - 1)
	vtHeight := uint32(timings.VSyncWidth + timings.VBackPorch + timings.VActive + timings.VFrontPorch - 1)

	esp.LCD_CAM.SetLCD_CTRL_LCD_HB_FRONT(hbFront)
	esp.LCD_CAM.SetLCD_CTRL_LCD_VA_HEIGHT(vaHeight)
	esp.LCD_CAM.SetLCD_CTRL_LCD_VT_HEIGHT(vtHeight)
	esp.LCD_CAM.SetLCD_CTRL_LCD_RGB_MODE_EN(1)

	vbFront := uint32(timings.VBackPorch + timings.VSyncWidth - 1)
	haWidth := uint32(timings.HActive - 1)
	htWidth := uint32(timings.HSyncWidth + timings.HBackPorch + timings.HActive + timings.HFrontPorch - 1)

	esp.LCD_CAM.SetLCD_CTRL1_LCD_VB_FRONT(vbFront)
	esp.LCD_CAM.SetLCD_CTRL1_LCD_HA_WIDTH(haWidth)
	esp.LCD_CAM.SetLCD_CTRL1_LCD_HT_WIDTH(htWidth)

	esp.LCD_CAM.SetLCD_CTRL2_LCD_VSYNC_WIDTH(uint32(timings.VSyncWidth - 1))
	esp.LCD_CAM.SetLCD_CTRL2_LCD_VSYNC_IDLE_POL(1)
	esp.LCD_CAM.SetLCD_CTRL2_LCD_HS_BLANK_EN(1)
	esp.LCD_CAM.SetLCD_CTRL2_LCD_HSYNC_WIDTH(uint32(timings.HSyncWidth - 1))
	esp.LCD_CAM.SetLCD_CTRL2_LCD_HSYNC_IDLE_POL(1)

	if pixFmt == PixelFormatRGB565 {
		esp.LCD_CAM.SetLCD_USER_LCD_2BYTE_EN(1)
	} else {
		esp.LCD_CAM.SetLCD_USER_LCD_2BYTE_EN(0)
	}

	esp.LCD_CAM.SetLCD_USER_LCD_ALWAYS_OUT_EN(1)
	esp.LCD_CAM.SetLCD_USER_LCD_DOUT(1)
	esp.LCD_CAM.SetLCD_MISC_LCD_NEXT_FRAME_EN(1)
	esp.LCD_CAM.SetLCD_MISC_LCD_BK_EN(1)
}

func (d *DSI) startDMA(buf unsafe.Pointer, bufLen uint32) {
	var descIdx uint32
	ptr := uintptr(buf)
	rem := bufLen

	for rem > 0 && descIdx < maxLCDDMADesc {
		chunk := min(rem, 4092) // max 12-bit word-aligned size
		rem -= chunk
		isLast := rem == 0 || descIdx == maxLCDDMADesc-1

		d.dmaDesc[descIdx].flags = buildDMADescriptorFlags(chunk, 0, isLast, true)
		d.dmaDesc[descIdx].buf = unsafe.Pointer(ptr)
		if isLast {
			d.dmaDesc[descIdx].next = &d.dmaDesc[0]
		} else {
			d.dmaDesc[descIdx].next = &d.dmaDesc[descIdx+1]
		}

		descIdx++
		ptr += uintptr(chunk)
	}
	d.dmaDescCount = descIdx

	esp.SYSTEM.SetPERIP_CLK_EN1_DMA_CLK_EN(1)
	esp.SYSTEM.SetPERIP_RST_EN1_DMA_RST(1)
	esp.SYSTEM.SetPERIP_RST_EN1_DMA_RST(0)

	esp.DMA.SetMISC_CONF_CLK_EN(1)

	ch := &esp.DMA.CH[0]
	ch.SetOUT_CONF0_OUT_RST(1)
	ch.SetOUT_CONF0_OUT_RST(0)
	ch.SetOUT_CONF0_OUTDSCR_BURST_EN(1)
	ch.SetOUT_CONF0_OUT_DATA_BURST_EN(1)

	ch.SetOUT_CONF1_OUT_CHECK_OWNER(0)
	ch.SetOUT_CONF1_OUT_EXT_MEM_BK_SIZE(2) // 64-byte bursts when reading PSRAM
	ch.SetOUT_PRI_TX_PRI(15)

	ch.SetOUT_PERI_SEL_PERI_OUT_SEL(gdmaPeriLCDCAM)

	headAddr := uint32(uintptr(unsafe.Pointer(&d.dmaDesc[0])))
	ch.OUT_LINK.Set((headAddr & esp.DMA_CH_OUT_LINK_OUTLINK_ADDR_Msk) | esp.DMA_CH_OUT_LINK_OUTLINK_START)

	esp.LCD_CAM.SetLCD_MISC_LCD_AFIFO_RESET(1)
	esp.LCD_CAM.SetLCD_MISC_LCD_AFIFO_RESET(0)
	esp.LCD_CAM.SetLCD_USER_LCD_RESET(1)
	esp.LCD_CAM.SetLCD_USER_LCD_RESET(0)

	for range 1000 {
	}

	esp.LCD_CAM.SetLCD_USER_LCD_UPDATE(1)
	esp.LCD_CAM.SetLCD_USER_LCD_START(1)
}

func (d *DSI) updateDMABuf(buf unsafe.Pointer) {
	if d.dmaDescCount == 0 {
		return
	}
	ptr := uintptr(buf)
	for i := range d.dmaDescCount {
		chunk := uintptr(d.dmaDesc[i].flags & 0xFFF)
		d.dmaDesc[i].buf = unsafe.Pointer(ptr)
		ptr += chunk
	}
}
