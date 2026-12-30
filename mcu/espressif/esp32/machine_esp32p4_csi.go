//go:build soc.esp32p4

// ESP32-P4 MIPI CSI-2 Host, D-PHY RX, CSI Bridge, ISP demosaic pipeline, and
// DW-GDMA CH1 frame capture driver.
//
// Implements hal.CSIReceiver for continuous capture into caller-owned
// 64-byte-aligned PSRAM or SRAM framebuffers, coexisting concurrently with
// MIPI DSI on DW-GDMA CH0 and shared LDO3 (VDD_MIPI_DPHY).

package esp32

import (
	"device/riscv"
	"errors"
	"runtime/interrupt"
	"sync/atomic"
	"time"
	"unsafe"

	"go.helvionics.tech/soc/hal"
	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

// Errors returned by the ESP32-P4 MIPI CSI-2 driver.
var (
	ErrCSINotInitialized = errors.New("csi: controller not initialized")
	ErrCSIBadLanes       = errors.New("csi: number of data lanes must be 1 or 2")
	ErrCSIBufferError    = errors.New("csi: need 2 or 3 framebuffers of at least one full frame")
	ErrCSIBadAlignment   = errors.New("csi: framebuffers must be 64-byte aligned")
	ErrCSICaptureTimeout = errors.New("csi: frame capture timeout")
	ErrCSIDMAFault       = errors.New("csi: DMA stopped after repeated bus errors")
)

const (
	csiCacheLineBytes   = 64
	csiFrameTimeout     = 500 * time.Millisecond
	csiMaxFaultStreak   = 8
	csiDefaultISPClkHz  = 120_000_000
	csiBridgeAFullThrd  = 960
	csiBridgeBurstLen   = 512
	csiBridgeDTMin      = 0x12
	csiBridgeDTMax      = 0x2F
	csiDPHYRegHSFreq    = 0x44
	ispIntAllMask       = 0x1FFFFFFF
	csiBridgeIntErrMask = esp.CSI_BRIG_INT_RAW_VADR_NUM_GT |
		esp.CSI_BRIG_INT_RAW_VADR_NUM_LT |
		esp.CSI_BRIG_INT_RAW_DISCARD |
		esp.CSI_BRIG_INT_RAW_CSI_BUF_OVERRUN |
		esp.CSI_BRIG_INT_RAW_CSI_ASYNC_FIFO_OVF
)

// CSIConfig configures the ESP32-P4 MIPI CSI-2 Host, D-PHY RX, CSI Bridge,
// and optional ISP demosaicing pipeline.
type CSIConfig struct {
	NumDataLanes    uint8            // 1 or 2 (required)
	LaneBitRateMbps uint32           // Per-lane HS bitrate in Mbps, 90..1500 (required)
	Width           uint16           // Active frame width in pixels, 1..1920 (required)
	Height          uint16           // Active frame height in lines, 1..1080 (required)
	InputFormat     hal.CameraFormat // RAW8, RAW10, or RAW12
	OutputFormat    hal.CameraFormat // RAW8 (ISP bypass), RGB565, RGB888, or YUV422
	BayerOrder      hal.BayerOrder   // Sensor CFA order (used when ISP demosaics RAW)
	ISPClockHz      uint32           // ISP clock in Hz (default 120 MHz when ISP enabled)
	PhyPowerLDO     LDOChannel       // Internal LDO powering VDD_MIPI_DPHY (0 = external)
	PhyPowerMV      uint32           // D-PHY supply voltage in mV (default 2500 when PhyPowerLDO != 0)
	ByteSwap        bool             // Swap byte order in CSI bridge
}

// CSI implements hal.CSIReceiver for ESP32-P4 using DW-GDMA channel 1.
type CSI struct {
	frameBytes    uint32
	transferWords uint32
	bufs          [3][]byte
	bufAddrs      [3]uintptr
	numBufs       uint8
	dmaIdx        uint8         // Buffer currently being written by DW-GDMA CH1.
	readyIdx      atomic.Uint32 // Most recently completed buffer index.
	userIdx       uint8         // Buffer currently held by caller (3-buffer mode).
	frameReady    atomic.Bool
	frames        atomic.Uint32
	dropped       atomic.Uint32
	overruns      atomic.Uint32
	dmaFaults     atomic.Uint32
	faultStreak   atomic.Uint32
	running       atomic.Bool
	irqWired      bool
	inited        bool
}

var _ hal.CSIReceiver = (*CSI)(nil)

// activeESP32P4CSI holds the single on-chip MIPI CSI instance for ISR dispatch.
var activeESP32P4CSI *CSI

// csiHostHW returns MIPI_CSI_HOST from a constant address to avoid .data cache hazards.
func csiHostHW() *esp.CSI_HOST_Type {
	return (*esp.CSI_HOST_Type)(unsafe.Pointer(uintptr(0x5009f000)))
}

// csiBridgeHW returns MIPI_CSI_BRIDGE from a constant address.
func csiBridgeHW() *esp.CSI_BRIG_Type {
	return (*esp.CSI_BRIG_Type)(unsafe.Pointer(uintptr(0x5009f800)))
}

// ispHW returns ISP from a constant address.
func ispHW() *esp.ISP_Type {
	return (*esp.ISP_Type)(unsafe.Pointer(uintptr(0x500a1000)))
}

// enableCSISPLL ensures SPLL (480 MHz) and its 20/160/240 MHz taps are powered
// and ungated for the CSI D-PHY config clock and ISP clock.
func enableCSISPLL() {
	r := pmuImmReg()
	r.Set(r.Get() | (1 << 28) | (1 << 24))
	r.Set(r.Get() | (1 << 18))
	esp.LP_AON_CLKRST.SetLP_AONCLKRST_HP_CLK_CTRL_LP_AONCLKRST_HP_SPLL_480M_CLK_EN(1)
	esp.HP_SYS_CLKRST.SetREF_CLK_CTRL2_REF_20M_CLK_EN(1)
	esp.HP_SYS_CLKRST.SetREF_CLK_CTRL1_REF_240M_CLK_EN(1)
	esp.HP_SYS_CLKRST.SetREF_CLK_CTRL2_REF_160M_CLK_EN(1)
}

// Init brings up VDD_MIPI_DPHY (if configured), shared DW-GDMA, CSI clocks,
// D-PHY RX, CSI Host, CSI Bridge, and the ISP pipeline. If capture is already
// running, Init stops it first.
func (c *CSI) Init(cfg CSIConfig) error {
	if c.running.Load() {
		if err := c.Stop(); err != nil {
			return err
		}
	}
	c.inited = false
	c.numBufs = 0

	if cfg.NumDataLanes < 1 || cfg.NumDataLanes > 2 {
		return ErrCSIBadLanes
	}
	hsFreq, err := csiPHYHSFreqRange(cfg.LaneBitRateMbps)
	if err != nil {
		return err
	}
	inType, inBpp, err := ispInputFormat(cfg.InputFormat)
	if err != nil {
		return err
	}
	outFmt, err := ispOutputFormatFor(cfg.OutputFormat)
	if err != nil {
		return err
	}
	frameBytes, transferWords, err := csiFrameGeometry(cfg.Width, cfg.Height, inBpp, outFmt.bpp)
	if err != nil {
		return err
	}

	useISP := outFmt.demosaic || cfg.InputFormat != cfg.OutputFormat
	var ispClk ispClock
	if useISP {
		hz := cfg.ISPClockHz
		if hz == 0 {
			hz = csiDefaultISPClkHz
		}
		ispClk, err = ispClockFor(hz)
		if err != nil {
			return err
		}
	}

	// 1. Power VDD_MIPI_DPHY (typically LDO3 at 2.5 V, shared with DSI).
	if cfg.PhyPowerLDO != 0 {
		mv := cfg.PhyPowerMV
		if mv == 0 {
			mv = 2500
		}
		if err := LDOConfigure(cfg.PhyPowerLDO, mv); err != nil {
			return err
		}
		time.Sleep(5 * time.Millisecond)
	}

	// 2. Ensure DW-GDMA is initialized once before configuring the bridge.
	if err := gdmaInit(); err != nil {
		return err
	}

	// 3. Enable CSI Host, Bridge, and D-PHY RX clocks and reset blocks.
	initCSIClocks()

	// 4. Program CSI D-PHY RX and DesignWare CSI-2 Host.
	initCSIHostAndPHY(cfg.NumDataLanes, hsFreq)

	// 5. Configure MIPI_CSI_BRIDGE framing, filtering, and DMA flow control.
	initCSIBridge(cfg.Width, cfg.Height, cfg.ByteSwap)

	// 6. Configure hardware ISP pipeline when converting RAW Bayer to RGB/YUV.
	if useISP {
		initISP(cfg, inType, outFmt, ispClk)
	}

	c.frameBytes = frameBytes
	c.transferWords = transferWords
	c.inited = true
	activeESP32P4CSI = c
	return nil
}

func initCSIClocks() {
	enableCSISPLL()

	// CSI Host bus clock and reset.
	esp.HP_SYS_CLKRST.SetSOC_CLK_CTRL1_CSI_HOST_SYS_CLK_EN(0)
	esp.HP_SYS_CLKRST.SetSOC_CLK_CTRL1_CSI_HOST_SYS_CLK_EN(1)
	esp.HP_SYS_CLKRST.SetHP_RST_EN0_RST_EN_CSI_HOST(1)
	esp.HP_SYS_CLKRST.SetHP_RST_EN0_RST_EN_CSI_HOST(0)

	// CSI Bridge bus clock and reset.
	esp.HP_SYS_CLKRST.SetSOC_CLK_CTRL1_CSI_BRG_SYS_CLK_EN(1)
	esp.HP_SYS_CLKRST.SetHP_RST_EN0_RST_EN_CSI_BRG(1)
	esp.HP_SYS_CLKRST.SetHP_RST_EN0_RST_EN_CSI_BRG(0)

	// CSI D-PHY configuration clock (0 = PLL_F20M).
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL03_MIPI_CSI_DPHY_CLK_SRC_SEL(0)
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL03_MIPI_CSI_DPHY_CFG_CLK_EN(0)
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL03_MIPI_CSI_DPHY_CFG_CLK_EN(1)

	riscv.Fence()

	brg := csiBridgeHW()
	brg.SetCLK_EN(1)
	brg.SetMEM_CTRL_CSI_BRIDGE_MEM_CLK_FORCE_ON(1)
	brg.SetHOST_CTRL_CSI_ENABLECLK(1)
	brg.SetHOST_CTRL_CSI_CFG_CLK_EN(1)
}

func csiPHYWriteReg(host *esp.CSI_HOST_Type, addr, val uint8) {
	host.PHY_TEST_CTRL0.Set(0)
	host.PHY_TEST_CTRL1.Set((1 << 16) | uint32(addr))
	host.PHY_TEST_CTRL0.Set(1 << 1) // TESTCLK high
	host.PHY_TEST_CTRL0.Set(0)      // TESTCLK low
	host.PHY_TEST_CTRL1.Set(uint32(val))
	host.PHY_TEST_CTRL0.Set(1 << 1)
	host.PHY_TEST_CTRL0.Set(0)
}

func initCSIHostAndPHY(lanes uint8, hsFreq uint8) {
	host := csiHostHW()

	// Hold D-PHY and CSI-2 Host in reset while programming test register 0x44.
	host.SetPHY_SHUTDOWNZ(0)
	host.SetDPHY_RSTZ(0)
	host.SetCSI2_RESETN(0)

	// Clear the D-PHY test interface.
	host.PHY_TEST_CTRL1.Set(1 << 16)
	host.PHY_TEST_CTRL0.Set(1) // TESTCLR high
	host.PHY_TEST_CTRL0.Set(0) // TESTCLR low

	csiPHYWriteReg(host, csiDPHYRegHSFreq, hsFreq<<1)

	// Release D-PHY and CSI-2 Host from reset.
	host.SetPHY_SHUTDOWNZ(1)
	host.SetDPHY_RSTZ(1)
	host.SetCSI2_RESETN(1)

	// Configure active data lanes, disable VCX and descrambler.
	host.SetN_LANES(uint32(lanes - 1))
	host.VC_EXTENSION.Set(1) // 1 = VCX disabled (active low)
	host.SCRAMBLING.Set(0)
}

func initCSIBridge(width, height uint16, byteSwap bool) {
	brg := csiBridgeHW()
	brg.SetCSI_EN_CSI_BRIG_EN(0)
	brg.SetCSI_EN_CSI_BRIG_RST(1)
	brg.SetCSI_EN_CSI_BRIG_RST(0)

	brg.SetFRAME_CFG_HADR_NUM(uint32(width))
	brg.SetFRAME_CFG_VADR_NUM(uint32(height))
	brg.SetFRAME_CFG_HAS_HSYNC_E(0)
	brg.SetBUF_FLOW_CTL_CSI_BUF_AFULL_THRD(csiBridgeAFullThrd)
	brg.SetDATA_TYPE_CFG_DATA_TYPE_MIN(csiBridgeDTMin)
	brg.SetDATA_TYPE_CFG_DATA_TYPE_MAX(csiBridgeDTMax)
	if byteSwap {
		brg.SetENDIAN_MODE_BYTE_ENDIAN_ORDER(1)
	} else {
		brg.SetENDIAN_MODE_BYTE_ENDIAN_ORDER(0)
	}
	brg.SetDMA_REQ_CFG_DMA_BURST_LEN(csiBridgeBurstLen)
	brg.SetDMA_REQ_CFG_CSI_DMA_FLOW_CONTROLLER(0)
}

func initISP(cfg CSIConfig, inType uint32, outFmt ispOutputFormat, clk ispClock) {
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL25_ISP_CLK_EN(1)
	esp.HP_SYS_CLKRST.SetHP_RST_EN0_RST_EN_ISP(1)
	esp.HP_SYS_CLKRST.SetHP_RST_EN0_RST_EN_ISP(0)
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL25_ISP_CLK_SRC_SEL(clk.source)
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL26_ISP_CLK_DIV_NUM(clk.div - 1)
	riscv.Fence()

	hw := ispHW()
	hw.CNTL.Set(0)
	hw.INT_CLR.Set(ispIntAllMask)
	hw.INT_ENA.Set(0)

	hw.SetCLK_EN(1)
	hw.SetCNTL_ISP_IN_SRC(0) // MIPI CSI
	hw.SetCNTL_MIPI_DATA_EN(1)
	hw.SetCNTL_ISP_DATA_TYPE(inType)
	hw.SetCNTL_ISP_OUT_TYPE(outFmt.outType)
	if outFmt.demosaic {
		hw.SetCNTL_DEMOSAIC_EN(1)
	}
	if outFmt.rgb2yuv {
		hw.SetCNTL_RGB2YUV_EN(1)
	}
	if outFmt.yuv2rgb {
		hw.SetCNTL_YUV2RGB_EN(1)
	}

	// ISP frame dimensions are 0-based (N-1), unlike CSI_BRIDGE.
	hw.SetFRAME_CFG_HADR_NUM(uint32(cfg.Width - 1))
	hw.SetFRAME_CFG_VADR_NUM(uint32(cfg.Height - 1))
	hw.SetFRAME_CFG_BAYER_MODE(uint32(cfg.BayerOrder))
	hw.SetFRAME_CFG_HSYNC_START_EXIST(0)
	hw.SetFRAME_CFG_HSYNC_END_EXIST(0)

	// Default demosaic parameters matching ESP-IDF isp_hal_demosaic_config(NULL).
	hw.DEMOSAIC_GRAD_RATIO.Set(0)
	hw.DEMOSAIC_MATRIX_CTRL.Set(0)

	// Apply sRGB gamma (y = x^(1/2.2)) and mild color saturation/contrast boost
	// when producing RGB/YUV output so linear Bayer sensor data looks natural.
	if outFmt.demosaic {
		initISPGammaAndColor(hw)
	}

	hw.SetCNTL_ISP_EN(1)
}

// initISPGammaAndColor programs a 16-segment sRGB gamma curve (uniform step
// 16 = 2^4) on R/G/B and enables the ISP color unit for vivid RGB output.
func initISPGammaAndColor(hw *esp.ISP_Type) {
	// 8 segments of width 2^4 = 16 packed 3 bits each: 4<<21 | 4<<18 | ... | 4.
	const gammaXUniform16 = 0x00924924
	// sRGB y = round(255 * (x/255)^(1/2.2)) at x = 16, 32, ..., 240, 255.
	const (
		gammaY1 = 73<<24 | 99<<16 | 120<<8 | 136
		gammaY2 = 151<<24 | 164<<16 | 176<<8 | 186
		gammaY3 = 196<<24 | 206<<16 | 215<<8 | 224
		gammaY4 = 232<<24 | 240<<16 | 248<<8 | 255
	)

	hw.GAMMA_RX1.Set(gammaXUniform16)
	hw.GAMMA_RX2.Set(gammaXUniform16)
	hw.GAMMA_RY1.Set(gammaY1)
	hw.GAMMA_RY2.Set(gammaY2)
	hw.GAMMA_RY3.Set(gammaY3)
	hw.GAMMA_RY4.Set(gammaY4)

	hw.GAMMA_GX1.Set(gammaXUniform16)
	hw.GAMMA_GX2.Set(gammaXUniform16)
	hw.GAMMA_GY1.Set(gammaY1)
	hw.GAMMA_GY2.Set(gammaY2)
	hw.GAMMA_GY3.Set(gammaY3)
	hw.GAMMA_GY4.Set(gammaY4)

	hw.GAMMA_BX1.Set(gammaXUniform16)
	hw.GAMMA_BX2.Set(gammaXUniform16)
	hw.GAMMA_BY1.Set(gammaY1)
	hw.GAMMA_BY2.Set(gammaY2)
	hw.GAMMA_BY3.Set(gammaY3)
	hw.GAMMA_BY4.Set(gammaY4)

	hw.SetGAMMA_CTRL_GAMMA_UPDATE(1)
	for i := 0; i < 10000 && hw.GetGAMMA_CTRL_GAMMA_UPDATE() != 0; i++ {
		riscv.Asm("nop")
	}
	hw.SetCNTL_GAMMA_EN(1)

	// Saturation = 1.375 (176/128), hue = 0, contrast = 1.09 (140/128), brightness = 0.
	hw.SetCLK_EN_CLK_COLOR_FORCE_ON(1)
	hw.COLOR_CTRL.Set(176 | (0 << 8) | (140 << 16) | (0 << 24))
	hw.SetCNTL_COLOR_EN(1)
}

// SetBuffers registers 2 or 3 caller-owned 64-byte-aligned framebuffers.
// Providing 3 buffers enables tear-free capture while the caller processes the
// previously returned frame.
func (c *CSI) SetBuffers(buffers ...[]byte) error {
	if !c.inited {
		return ErrCSINotInitialized
	}
	if len(buffers) < 2 || len(buffers) > 3 {
		return ErrCSIBufferError
	}
	if c.running.Load() {
		if err := c.Stop(); err != nil {
			return err
		}
	}
	for i, b := range buffers {
		if uint32(len(b)) < c.frameBytes {
			return ErrCSIBufferError
		}
		addr := uintptr(unsafe.Pointer(&b[0]))
		if addr%csiCacheLineBytes != 0 {
			return ErrCSIBadAlignment
		}
		c.bufs[i] = b[:c.frameBytes]
		c.bufAddrs[i] = addr
	}
	c.numBufs = uint8(len(buffers))
	return nil
}

// Start arms DW-GDMA channel 1 and enables MIPI_CSI_BRIDGE capture.
func (c *CSI) Start() error {
	if !c.inited {
		return ErrCSINotInitialized
	}
	if c.numBufs < 2 {
		return ErrCSIBufferError
	}
	if c.running.Load() {
		return nil
	}

	// Ensure no dirty CPU cache lines exist in capture buffers before DMA writes.
	for i := uint8(0); i < c.numBufs; i++ {
		CacheWriteBack(c.bufAddrs[i], uintptr(c.frameBytes))
		CacheInvalidate(c.bufAddrs[i], uintptr(c.frameBytes))
	}

	c.dmaIdx = 0
	c.readyIdx.Store(1)
	if c.numBufs == 3 {
		c.userIdx = 2
	} else {
		c.userIdx = 1
	}
	c.frameReady.Store(false)
	c.faultStreak.Store(0)

	gdmaCSIConfigure(c.transferWords)

	if !c.irqWired {
		gdmaWireIRQ()
		esp.INTERRUPT_CORE0.CORE_0_INTR_MAP[esp.IRQ_CSI_BRIDGE].Set(CPUInterruptFromCSIBridge + esp.CLICExtIntrNumOffset)
		interrupt.New(CPUInterruptFromCSIBridge, handleCSIBridgeIRQ).Enable()
		c.irqWired = true
	}

	brg := csiBridgeHW()
	brg.INT_CLR.Set(csiBridgeIntErrMask)
	brg.INT_ENA.Set(csiBridgeIntErrMask)

	c.running.Store(true)
	gdmaCSIStart(c.bufAddrs[c.dmaIdx])
	brg.SetCSI_EN_CSI_BRIG_EN(1)
	return nil
}

// Stop disables MIPI_CSI_BRIDGE and stops DW-GDMA channel 1.
func (c *CSI) Stop() error {
	if !c.inited {
		return ErrCSINotInitialized
	}
	c.running.Store(false)
	brg := csiBridgeHW()
	brg.INT_ENA.Set(0)
	brg.SetCSI_EN_CSI_BRIG_EN(0)
	gdmaCSIStop()
	c.frameReady.Store(false)
	return nil
}

// Capture blocks until a new frame has been written by DMA, invalidates CPU
// caches for that buffer, and returns the frame slice.
func (c *CSI) Capture() ([]byte, error) {
	if !c.inited || !c.running.Load() {
		return nil, ErrCSINotInitialized
	}
	deadline := time.Now().Add(csiFrameTimeout)
	for !c.frameReady.Load() {
		if c.faultStreak.Load() >= csiMaxFaultStreak {
			return nil, ErrCSIDMAFault
		}
		if time.Now().After(deadline) {
			return nil, ErrCSICaptureTimeout
		}
		gosched()
	}

	// Atomically claim the ready buffer and hand back the previous user buffer
	// so the ISR never overwrites the slice we are returning.
	state := interrupt.Disable()
	idx := uint8(c.readyIdx.Load())
	if c.numBufs == 3 {
		c.readyIdx.Store(uint32(c.userIdx))
		c.userIdx = idx
	}
	c.frameReady.Store(false)
	interrupt.Restore(state)

	CacheInvalidate(c.bufAddrs[idx], uintptr(c.frameBytes))
	return c.bufs[idx], nil
}

// FrameCount returns the monotonic count of completed CSI frames.
func (c *CSI) FrameCount() uint32 { return c.frames.Load() }

// DroppedCount returns the number of frames overwritten before Capture claimed them.
func (c *CSI) DroppedCount() uint32 { return c.dropped.Load() }

// OverrunCount returns the number of MIPI_CSI_BRIDGE error interrupts.
func (c *CSI) OverrunCount() uint32 { return c.overruns.Load() }

// DMAFaultCount returns the number of CSI transfers that ended with a DMA bus error.
func (c *CSI) DMAFaultCount() uint32 { return c.dmaFaults.Load() }

// PHYStatus returns the raw MIPI_CSI_HOST PHY_RX and PHY_STOPSTATE registers
// for hardware bring-up diagnostics.
func (c *CSI) PHYStatus() (phyRX, stopState uint32) {
	host := csiHostHW()
	return host.PHY_RX.Get(), host.PHY_STOPSTATE.Get()
}

// handleCSIDMAIRQ rotates the completed frame into readyIdx and re-arms CH1.
func handleCSIDMAIRQ() {
	ch := &gdmaHW().CH[1]
	status := ch.INTSTATUS0.Get()
	ch.INTCLEAR0.Set(status)

	c := activeESP32P4CSI
	if c == nil || !c.running.Load() || gdmaCSIBusy() {
		return
	}

	if status&gdmaIntErrors != 0 {
		c.dmaFaults.Add(1)
		if c.faultStreak.Add(1) < csiMaxFaultStreak {
			gdmaCSIStart(c.bufAddrs[c.dmaIdx])
		}
		return
	}

	if status&gdmaIntDone != 0 {
		c.faultStreak.Store(0)
		c.frames.Add(1)
		if c.frameReady.Load() {
			c.dropped.Add(1)
		}
		prevReady := uint8(c.readyIdx.Load())
		c.readyIdx.Store(uint32(c.dmaIdx))
		c.dmaIdx = prevReady
		c.frameReady.Store(true)
	}
	gdmaCSIStart(c.bufAddrs[c.dmaIdx])
}

// handleCSIBridgeIRQ clears and counts MIPI_CSI_BRIDGE error interrupts.
func handleCSIBridgeIRQ(interrupt.Interrupt) {
	brg := csiBridgeHW()
	st := brg.INT_ST.Get()
	if st != 0 {
		brg.INT_CLR.Set(st)
		if c := activeESP32P4CSI; c != nil {
			c.overruns.Add(1)
		}
	}
}
