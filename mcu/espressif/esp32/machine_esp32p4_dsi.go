//go:build soc.esp32p4

// ESP32-P4 MIPI DSI Host, D-PHY, DSI Bridge, and DW-GDMA video streamer driver.
//
// Implements hal.DSIController (command-mode short/long writes and BTA reads)
// and hal.DSIStreamer (continuous DPI video scanout from 64-byte-aligned PSRAM
// or SRAM framebuffers with VSYNC-synchronized double-buffered swaps).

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

// Errors returned by the ESP32-P4 MIPI DSI driver.
var (
	ErrDSINotInitialized = errors.New("dsi: controller not initialized")
	ErrDSIPHYLockTimeout = errors.New("dsi: D-PHY PLL lock timeout")
	ErrDSITXTimeout      = errors.New("dsi: command TX FIFO timeout")
	ErrDSIRXTimeout      = errors.New("dsi: BTA read timeout")
	ErrDSIPayloadTooLong = errors.New("dsi: payload longer than the 1024-byte TX FIFO")
	ErrDSISwapTimeout    = errors.New("dsi: VSYNC framebuffer swap timeout")
	ErrDSIDMAFault       = errors.New("dsi: DMA stopped after repeated bus errors")
	ErrDSIDMAStopTimeout = errors.New("dsi: DMA stop timeout")
	ErrDSIBadTimings     = errors.New("dsi: invalid video timings")
	ErrDSIBadLanes       = errors.New("dsi: number of data lanes must be 1 or 2")
	ErrDSIBadAlignment   = errors.New("dsi: framebuffer must be 64-byte aligned")
)

const (
	dsiCacheLineBytes = 64
	dsiPollLimit      = 1_000_000
	dsiFrameTimeout   = 100 * time.Millisecond
	dsiTXFIFOBytes    = 1024 // Measured on ESP32-P4 rev 1.
	dsiMaxFaultStreak = 8    // Bus errors in a row before the ISR gives up.
)

// D-PHY test-interface registers.
const (
	dphyRegVCOControl  = 0x10
	dphyRegChargePump  = 0x11
	dphyRegLoopFilter  = 0x12
	dphyRegInputDiv    = 0x17
	dphyRegFeedback    = 0x18 // Two writes: low 5 bits, then high bits with bit 7 set.
	dphyRegDivOverride = 0x19
	dphyRegHSFreqRange = 0x44
)

// DSIConfig configures the ESP32-P4 MIPI DSI Host, D-PHY, and DPI bridge.
type DSIConfig struct {
	NumDataLanes       uint8       // 1 or 2 (required)
	LaneBitRateMbps    uint32      // Per-lane HS bit rate in Mbps, 80..1500 (required)
	PixelFormat        PixelFormat // PixelFormatRGB565 or PixelFormatRGB888
	PhyPowerLDO        LDOChannel  // Internal LDO powering VDD_MIPI_DPHY (0 = external, e.g. LDO3)
	PhyPowerMV         uint32      // D-PHY supply voltage in mV (default 2500 when PhyPowerLDO != 0)
	UseContinuousClock bool        // Keep HS clock lane active during blanking (required by TC358762)
}

// DSI implements hal.DSIController and hal.DSIStreamer for ESP32-P4. It uses
// DW-GDMA channel 0.
type DSI struct {
	frameBytes  uint32
	activeFB    uintptr
	pendingFB   atomic.Uintptr // Next framebuffer, 0 when none is queued.
	frames      atomic.Uint32
	underruns   atomic.Uint32
	dmaFaults   atomic.Uint32
	faultStreak atomic.Uint32
	running     atomic.Bool
	irqWired    bool
	inited      bool
}

var _ hal.LittleEndianStreamer = (*DSI)(nil)

// activeESP32P4DSI holds the single on-chip MIPI DSI instance for ISR dispatch.
var activeESP32P4DSI *DSI

// dsiHostHW returns the MIPI_DSI_HOST register block from a constant address
// to avoid .data pointer cache-eviction hazards during large PSRAM transfers.
func dsiHostHW() *esp.DSI_HOST_Type {
	return (*esp.DSI_HOST_Type)(unsafe.Pointer(uintptr(0x500a0000)))
}

// dsiBridgeHW returns the MIPI_DSI_BRIDGE register block from a constant address.
func dsiBridgeHW() *esp.DSI_BRG_Type {
	return (*esp.DSI_BRG_Type)(unsafe.Pointer(uintptr(0x500a0800)))
}

// Init brings up the D-PHY LDO power rail (if configured), clocks, D-PHY PLL,
// DesignWare DSI Host (in LP Command Mode), and DSI Bridge timing registers.
// After Init returns nil, WriteShort, WriteLong, and ReadShort are immediately
// usable for panel/bridge initialization. Init stops running video first.
func (d *DSI) Init(cfg DSIConfig, timings VideoTimings) error {
	if d.running.Load() {
		if err := d.StopVideo(); err != nil {
			return err
		}
	}
	d.inited = false
	d.activeFB = 0

	if cfg.NumDataLanes < 1 || cfg.NumDataLanes > 2 {
		return ErrDSIBadLanes
	}
	if timings.HActive == 0 || timings.VActive == 0 {
		return ErrDSIBadTimings
	}
	pll, err := dphyPLLFor(cfg.LaneBitRateMbps)
	if err != nil {
		return err
	}
	clk, err := dpiClockFor(timings.PCLK)
	if err != nil {
		return err
	}

	// 1. Power the MIPI D-PHY analog rail (typically LDO3 at 2.5 V).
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

	// 2. Reset the DMA before the bridge is configured.
	if err := gdmaInit(); err != nil {
		return err
	}

	// 3. Configure DSI system, D-PHY, and DPI clocks, then release bridge reset.
	initDSIClocks(clk)

	// 4. Configure and lock the Synopsys D-PHY PLL.
	if err := initDPHY(cfg.NumDataLanes, pll); err != nil {
		return err
	}

	// 5. Configure DSI Host in LP Command Mode and prepare DPI video timings.
	initDSIHost(cfg, timings, pll, clk)

	// 6. Configure MIPI_DSI_BRIDGE pixel format, DPI generator, and DMA credits.
	_, _, bpp := dsiFormat(cfg.PixelFormat)
	d.frameBytes = uint32(timings.HActive) * uint32(timings.VActive) * bpp
	initDSIBridge(cfg.PixelFormat, timings, d.frameWords())

	d.inited = true
	activeESP32P4DSI = d
	return nil
}

// frameWords returns the frame size in 64-bit words, rounded up.
func (d *DSI) frameWords() uint32 { return (d.frameBytes + 7) / 8 }

func initDSIClocks(clk dpiClock) {
	// Power on SPLL (480 MHz) in PMU and ungate its 240 MHz / 160 MHz taps for DPI_CLK.
	// In PMU_IMM_HP_CK_POWER: bit 28 = XPD_SPLL, bit 24 = XPD_SPLL_I2C, bit 18 = SPLL_ICG.
	if clk.source != dpiClkXTAL {
		r := pmuImmReg()
		r.Set(r.Get() | (1 << 28) | (1 << 24))
		r.Set(r.Get() | (1 << 18))
		esp.LP_AON_CLKRST.SetLP_AONCLKRST_HP_CLK_CTRL_LP_AONCLKRST_HP_SPLL_480M_CLK_EN(1)
		esp.HP_SYS_CLKRST.SetREF_CLK_CTRL1_REF_240M_CLK_EN(1)
		esp.HP_SYS_CLKRST.SetREF_CLK_CTRL2_REF_160M_CLK_EN(1)
	}

	esp.HP_SYS_CLKRST.SetSOC_CLK_CTRL1_DSI_SYS_CLK_EN(1)

	// Reset the DSI bridge cleanly before enabling peripheral clocks.
	esp.HP_SYS_CLKRST.SetHP_RST_EN0_RST_EN_DSI_BRG(1)
	esp.HP_SYS_CLKRST.SetHP_RST_EN0_RST_EN_DSI_BRG(0)

	// D-PHY configuration clock (XTAL 40 MHz) and PLL reference clock (XTAL/2 = 20 MHz).
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL02_MIPI_DSI_DPHY_CLK_SRC_SEL(0)
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL03_MIPI_DSI_DPHY_CFG_CLK_EN(1)
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL03_MIPI_DSI_DPHY_PLL_REFCLK_SRC_SEL(0)
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL03_MIPI_DSI_DPHY_PLL_REFCLK_DIV_NUM(1) // div = 2 -> 20 MHz
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL03_MIPI_DSI_DPHY_PLL_REFCLK_EN(1)

	// DPI pixel clock.
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL03_MIPI_DSI_DPICLK_SRC_SEL(clk.source)
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL03_MIPI_DSI_DPICLK_DIV_NUM(clk.div - 1)
	esp.HP_SYS_CLKRST.SetPERI_CLK_CTRL03_MIPI_DSI_DPICLK_EN(1)

	riscv.Fence()

	brg := dsiBridgeHW()
	brg.SetCLK_EN(1)
	brg.SetMEM_CLK_CTRL_DSI_BRIDGE_MEM_CLK_FORCE_ON(1)
	brg.SetMEM_CLK_CTRL_DSI_MEM_CLK_FORCE_ON(1)
	brg.SetHOST_CTRL_DSI_CFG_REF_CLK_EN(1)
}

// dphyWrite sends an address byte (TESTEN high), then the values (TESTEN low),
// over the D-PHY test interface.
func dphyWrite(host *esp.DSI_HOST_Type, addr uint8, vals ...uint8) {
	host.SetPHY_TST_CTRL1_PHY_TESTEN(1)
	dphyClockByte(host, addr)
	host.SetPHY_TST_CTRL1_PHY_TESTEN(0)
	for _, v := range vals {
		dphyClockByte(host, v)
	}
}

func dphyClockByte(host *esp.DSI_HOST_Type, b uint8) {
	host.SetPHY_TST_CTRL1_PHY_TESTDIN(uint32(b))
	host.SetPHY_TST_CTRL0_PHY_TESTCLK(1)
	host.SetPHY_TST_CTRL0_PHY_TESTCLK(0)
}

func initDPHY(lanes uint8, pll dphyPLL) error {
	host := dsiHostHW()

	// Hold host and D-PHY in reset while programming the indirect test bus.
	host.SetPWR_UP_SHUTDOWNZ(0)
	host.PHY_RSTZ.Set(0)

	// Clear D-PHY test interface.
	host.SetPHY_TST_CTRL0_PHY_TESTCLR(1)
	host.SetPHY_TST_CTRL0_PHY_TESTCLK(0)
	host.SetPHY_TST_CTRL1_PHY_TESTEN(0)
	for i := 0; i < 16; i++ {
		riscv.Asm("nop")
	}
	host.SetPHY_TST_CTRL0_PHY_TESTCLR(0)

	// Program HS frequency range and PLL N/M/VCO/CP/LPF parameters.
	dphyWrite(host, dphyRegHSFreqRange, pll.hsFreqRange<<1)
	dphyWrite(host, dphyRegVCOControl, pll.vcoControl)
	dphyWrite(host, dphyRegChargePump, 0x06)
	dphyWrite(host, dphyRegLoopFilter, 0x08)
	dphyWrite(host, dphyRegInputDiv, uint8(pll.n-1))
	dphyWrite(host, dphyRegFeedback, uint8((pll.m-1)&0x1F), uint8(0x80|(pll.m-1)>>5))
	dphyWrite(host, dphyRegDivOverride, 0x30)

	// Configure active lane count and LP/HS transition timers.
	host.SetPHY_IF_CFG_N_LANES(uint32(lanes - 1))
	host.SetPHY_IF_CFG_PHY_STOP_WAIT_TIME(0x28)
	host.SetPHY_TMR_LPCLK_CFG_PHY_CLKLP2HS_TIME(0x20)
	host.SetPHY_TMR_LPCLK_CFG_PHY_CLKHS2LP_TIME(0x20)
	host.SetPHY_TMR_CFG_PHY_LP2HS_TIME(0x20)
	host.SetPHY_TMR_CFG_PHY_HS2LP_TIME(0x20)
	host.PHY_TMR_RD_CFG.Set(10000)

	// Release D-PHY from shutdown and reset, then enable the clock lane.
	host.SetPHY_RSTZ_PHY_SHUTDOWNZ(1)
	host.SetPHY_RSTZ(1)
	host.SetPHY_RSTZ_PHY_ENABLECLK(1)

	// Wait for PLL lock and clock lane stop state.
	for i := 0; i < dsiPollLimit; i++ {
		if host.GetPHY_STATUS_PHY_LOCK() != 0 && host.GetPHY_STATUS_PHY_STOPSTATECLKLANE() != 0 {
			return nil
		}
		riscv.Asm("nop")
	}
	return ErrDSIPHYLockTimeout
}

func initDSIHost(cfg DSIConfig, t VideoTimings, pll dphyPLL, clk dpiClock) {
	host := dsiHostHW()
	_, colorCoding, _ := dsiFormat(cfg.PixelFormat)
	byteClocks := func(pixels uint16) uint32 {
		return dsiByteClocks(uint32(pixels), clk.hz, pll.laneByteClkHz)
	}

	host.SetPWR_UP_SHUTDOWNZ(0)

	// TX escape clock (<= 20 MHz) and timeout clock divider.
	host.SetCLKMGR_CFG_TX_ESC_CLK_DIVISION(dsiEscapeDiv(pll.laneByteClkHz))
	host.SetCLKMGR_CFG_TO_CLK_DIVISION(10)

	// Enable EoTp, BTA, RX ECC, and RX CRC handling.
	host.SetPCKHDL_CFG_EOTP_TX_EN(1)
	host.SetPCKHDL_CFG_BTA_EN(1)
	host.SetPCKHDL_CFG_ECC_RX_EN(1)
	host.SetPCKHDL_CFG_CRC_RX_EN(1)

	// Configure all command-mode packet types for Low-Power (LP) transmission
	// so panel/bridge initialization works reliably before HS video starts.
	host.SetCMD_MODE_CFG_TEAR_FX_EN(0)
	host.SetCMD_MODE_CFG_ACK_RQST_EN(0)
	host.SetCMD_MODE_CFG_GEN_SW_0P_TX(1)
	host.SetCMD_MODE_CFG_GEN_SW_1P_TX(1)
	host.SetCMD_MODE_CFG_GEN_SW_2P_TX(1)
	host.SetCMD_MODE_CFG_GEN_SR_0P_TX(1)
	host.SetCMD_MODE_CFG_GEN_SR_1P_TX(1)
	host.SetCMD_MODE_CFG_GEN_SR_2P_TX(1)
	host.SetCMD_MODE_CFG_GEN_LW_TX(1)
	host.SetCMD_MODE_CFG_DCS_SW_0P_TX(1)
	host.SetCMD_MODE_CFG_DCS_SW_1P_TX(1)
	host.SetCMD_MODE_CFG_DCS_SR_0P_TX(1)
	host.SetCMD_MODE_CFG_DCS_LW_TX(1)
	host.SetCMD_MODE_CFG_MAX_RD_PKT_SIZE(1)

	// Prepare DPI video-mode registers (active once MODE_CFG switches to 0).
	host.SetDPI_VCID(0)
	host.SetDPI_COLOR_CODING(colorCoding)
	host.SetDPI_COLOR_CODING_LOOSELY18_EN(0)
	host.DPI_CFG_POL.Set(0) // Active-high DE, VSYNC, HSYNC

	host.SetVID_MODE_CFG_VID_MODE_TYPE(2) // Burst
	host.SetVID_MODE_CFG_LP_VSA_EN(1)
	host.SetVID_MODE_CFG_LP_VBP_EN(1)
	host.SetVID_MODE_CFG_LP_VFP_EN(1)
	host.SetVID_MODE_CFG_LP_VACT_EN(1)
	host.SetVID_MODE_CFG_LP_HBP_EN(1)
	host.SetVID_MODE_CFG_LP_HFP_EN(1)
	host.SetVID_MODE_CFG_LP_CMD_EN(1)
	host.SetVID_MODE_CFG_FRAME_BTA_ACK_EN(0)

	host.SetVID_PKT_SIZE(uint32(t.HActive))
	host.SetVID_NUM_CHUNKS(0)
	host.SetVID_NULL_SIZE(0)
	host.SetVID_HSA_TIME(byteClocks(t.HSyncWidth))
	host.SetVID_HBP_TIME(byteClocks(t.HBackPorch))
	host.SetVID_HLINE_TIME(byteClocks(t.HSyncWidth + t.HBackPorch + t.HActive + t.HFrontPorch))
	host.SetVID_VSA_LINES_VSA_LINES(uint32(t.VSyncWidth))
	host.SetVID_VBP_LINES_VBP_LINES(uint32(t.VBackPorch))
	host.SetVID_VFP_LINES_VFP_LINES(uint32(t.VFrontPorch))
	host.SetVID_VACTIVE_LINES_V_ACTIVE_LINES(uint32(t.VActive))

	// The clock lane drops to LP in blanking unless the panel needs it running.
	autoClockLane := uint32(1)
	if cfg.UseContinuousClock {
		autoClockLane = 0
	}
	host.SetLPCLK_CTRL_PHY_TXREQUESTCLKHS(1)
	host.SetLPCLK_CTRL_AUTO_CLKLANE_CTRL(autoClockLane)

	// Start in Command Mode so callers can initialize the panel/bridge first.
	host.SetMODE_CFG_CMD_VIDEO_MODE(1)
	host.SetPWR_UP_SHUTDOWNZ(1)
}

func initDSIBridge(format PixelFormat, t VideoTimings, frameWords uint32) {
	brg := dsiBridgeHW()
	pixelType, _, _ := dsiFormat(format)

	brg.SetEN_DSI_EN(0)
	brg.SetDPI_MISC_CONFIG_DPI_EN(0)

	// Pixel encoding from DW-GDMA raw buffer to DPI bus.
	brg.SetPIXEL_TYPE_RAW_TYPE(pixelType)
	brg.SetPIXEL_TYPE_DPI_TYPE(pixelType)
	brg.SetPIXEL_TYPE_DATA_IN_TYPE(0) // RGB
	brg.SetPIXEL_TYPE_DPI_CONFIG(0)

	// DPI timing generator registers.
	brg.SetDPI_H_CFG0_HTOTAL(uint32(t.HSyncWidth + t.HBackPorch + t.HActive + t.HFrontPorch))
	brg.SetDPI_H_CFG0_HDISP(uint32(t.HActive))
	brg.SetDPI_H_CFG1_HBANK(uint32(t.HBackPorch))
	brg.SetDPI_H_CFG1_HSYNC(uint32(t.HSyncWidth))
	brg.SetDPI_V_CFG0_VTOTAL(uint32(t.VSyncWidth + t.VBackPorch + t.VActive + t.VFrontPorch))
	brg.SetDPI_V_CFG0_VDISP(uint32(t.VActive))
	brg.SetDPI_V_CFG1_VBANK(uint32(t.VBackPorch))
	brg.SetDPI_V_CFG1_VSYNC(uint32(t.VSyncWidth))

	// DMA flow control (0 = DMA is flow controller, matching gdmaCfg1),
	// burst length, frame word count, and FIFO credit setup.
	brg.SetDMA_FLOW_CTRL_DSI_DMA_FLOW_CONTROLLER(0)
	brg.SetDMA_REQ_CFG_DMA_BURST_LEN(256)
	brg.SetRAW_BUF_CREDIT_CTL_CREDIT_THRD(0x180)
	brg.SetRAW_BUF_CREDIT_CTL_CREDIT_BURST_THRD(0x100)
	brg.SetRAW_BUF_CREDIT_CTL_CREDIT_RESET(1)
	brg.SetRAW_BUF_CREDIT_CTL_CREDIT_RESET(0)

	brg.SetRAW_NUM_CFG_RAW_NUM_TOTAL(frameWords)
	brg.SetRAW_NUM_CFG_UNALIGN_64BIT_EN(0)
	brg.SetRAW_NUM_CFG_RAW_NUM_TOTAL_SET(1)
	brg.SetDMA_BLOCK_INTERVAL_RAW_NUM_TOTAL_AUTO_RELOAD(1)
	brg.SetDMA_BLOCK_INTERVAL_EN(0)

	// Latch DPI configuration shadow registers.
	brg.SetDPI_CONFIG_UPDATE(1)
}

// WriteShort sends a 4-byte MIPI DSI Short Packet (header only, no payload).
func (d *DSI) WriteShort(dt uint8, data0, data1 uint8) error {
	if !d.inited {
		return ErrDSINotInitialized
	}
	host := dsiHostHW()
	if err := waitGenCmdNotFull(host); err != nil {
		return err
	}
	host.GEN_HDR.Set(dsiPacketHeader(dt, data0, data1))
	return waitGenCmdEmpty(host)
}

// WriteLong sends a MIPI DSI Long Packet with a payload of up to 1024 bytes.
func (d *DSI) WriteLong(dt uint8, payload []byte) error {
	if !d.inited {
		return ErrDSINotInitialized
	}
	// The FIFO drains only after the header, so a longer payload would stall and
	// leave its words for the next packet.
	if len(payload) > dsiTXFIFOBytes {
		return ErrDSIPayloadTooLong
	}
	host := dsiHostHW()

	// Write payload in 32-bit little-endian words to GEN_PLD_DATA.
	for off := 0; off < len(payload); off += 4 {
		if err := waitGenPayloadNotFull(host); err != nil {
			return err
		}
		host.GEN_PLD_DATA.Set(dsiPayloadWord(payload[off:]))
	}

	if err := waitGenCmdNotFull(host); err != nil {
		return err
	}
	wc := uint16(len(payload))
	host.GEN_HDR.Set(dsiPacketHeader(dt, uint8(wc), uint8(wc>>8)))
	return waitGenCmdEmpty(host)
}

// ReadShort sends a read request with two parameter bytes, turns the bus around
// (BTA), and returns the first two bytes of the response.
func (d *DSI) ReadShort(dt uint8, data0, data1 uint8) ([2]byte, error) {
	if !d.inited {
		return [2]byte{}, ErrDSINotInitialized
	}
	host := dsiHostHW()

	// Drain any stale entries in the RX payload FIFO.
	for i := 0; i < 64 && host.GetCMD_PKT_STATUS_GEN_PLD_R_EMPTY() == 0; i++ {
		_ = host.GEN_PLD_DATA.Get()
	}

	if err := waitGenCmdNotFull(host); err != nil {
		return [2]byte{}, err
	}
	host.GEN_HDR.Set(dsiPacketHeader(dt, data0, data1))

	// Wait for BTA read transaction to finish and populate the RX FIFO.
	for i := 0; i < dsiPollLimit; i++ {
		if host.GetCMD_PKT_STATUS_GEN_RD_CMD_BUSY() == 0 &&
			host.GetCMD_PKT_STATUS_GEN_PLD_R_EMPTY() == 0 {
			w := host.GEN_PLD_DATA.Get()
			return [2]byte{byte(w), byte(w >> 8)}, nil
		}
		riscv.Asm("nop")
	}
	return [2]byte{}, ErrDSIRXTimeout
}

func waitGenCmdNotFull(host *esp.DSI_HOST_Type) error {
	for i := 0; i < dsiPollLimit; i++ {
		if host.GetCMD_PKT_STATUS_GEN_CMD_FULL() == 0 {
			return nil
		}
		riscv.Asm("nop")
	}
	return ErrDSITXTimeout
}

func waitGenCmdEmpty(host *esp.DSI_HOST_Type) error {
	for i := 0; i < dsiPollLimit; i++ {
		if host.GetCMD_PKT_STATUS_GEN_CMD_EMPTY() != 0 &&
			host.GetCMD_PKT_STATUS_GEN_PLD_W_EMPTY() != 0 {
			return nil
		}
		riscv.Asm("nop")
	}
	return ErrDSITXTimeout
}

func waitGenPayloadNotFull(host *esp.DSI_HOST_Type) error {
	for i := 0; i < dsiPollLimit; i++ {
		if host.GetCMD_PKT_STATUS_GEN_PLD_W_FULL() == 0 {
			return nil
		}
		riscv.Asm("nop")
	}
	return ErrDSITXTimeout
}

// LittleEndianPixels implements hal.LittleEndianStreamer.
func (d *DSI) LittleEndianPixels() bool { return true }

// framebufferAddr checks that fb holds a frame that the DMA can read.
func (d *DSI) framebufferAddr(fb []byte) (uintptr, error) {
	if uint32(len(fb)) < d.frameBytes {
		return 0, ErrDSIFramebufferError
	}
	addr := uintptr(unsafe.Pointer(&fb[0]))
	if addr%dsiCacheLineBytes != 0 {
		return 0, ErrDSIBadAlignment
	}
	return addr, nil
}

// SetFramebuffer assigns the primary framebuffer for continuous DMA scanout.
// The buffer must be 64-byte aligned and at least one full frame in length.
func (d *DSI) SetFramebuffer(primary []byte) error {
	if !d.inited {
		return ErrDSINotInitialized
	}
	addr, err := d.framebufferAddr(primary)
	if err != nil {
		return err
	}
	if d.running.Load() {
		if err := d.StopVideo(); err != nil {
			return err
		}
	}
	d.activeFB = addr
	return nil
}

// StartVideo switches the DSI Host to Video Mode and starts continuous DW-GDMA
// framebuffer scanout into MIPI_DSI_BRIDGE. It does nothing if video runs.
func (d *DSI) StartVideo() error {
	if !d.inited {
		return ErrDSINotInitialized
	}
	if d.activeFB == 0 {
		return ErrDSIFramebufferError
	}
	if d.running.Load() {
		return nil
	}

	// Flush CPU L1/L2 caches so AXI DW-GDMA reads freshly rendered pixels.
	CacheWriteBack(d.activeFB, uintptr(d.frameBytes))

	if gdmaBusy() {
		return ErrDSIDMAStopTimeout
	}
	gdmaConfigure(d.frameWords())

	// Wire CLIC interrupts once for frame-done DMA re-arm and bridge underrun tracking.
	if !d.irqWired {
		esp.INTERRUPT_CORE0.CORE_0_INTR_MAP[esp.IRQ_DMA].Set(CPUInterruptFromDMA + esp.CLICExtIntrNumOffset)
		interrupt.New(CPUInterruptFromDMA, handleDSIDMAIRQ).Enable()

		esp.INTERRUPT_CORE0.CORE_0_INTR_MAP[esp.IRQ_DSI_BRIDGE].Set(CPUInterruptFromDSIBridge + esp.CLICExtIntrNumOffset)
		interrupt.New(CPUInterruptFromDSIBridge, handleDSIBridgeIRQ).Enable()
		d.irqWired = true
	}

	dsiHostHW().SetMODE_CFG_CMD_VIDEO_MODE(0)
	brg := dsiBridgeHW()
	brg.SetINT_CLR_UNDERRUN(1)
	brg.SetINT_ENA_UNDERRUN(1)

	d.faultStreak.Store(0)
	d.running.Store(true)
	d.launch()
	return nil
}

// launch starts scanout from the top of the active framebuffer. The DMA fills
// the bridge FIFO before DPI output starts, so that pixel (0,0) comes first.
func (d *DSI) launch() {
	brg := dsiBridgeHW()
	brg.SetEN_DSI_EN(1)
	gdmaStart(d.activeFB)
	for i := 0; i < 10000 && brg.GetFIFO_FLOW_STATUS_RAW_BUF_DEPTH() == 0; i++ {
		riscv.Asm("nop")
	}
	brg.SetDPI_MISC_CONFIG_DPI_EN(1)
	brg.SetDPI_CONFIG_UPDATE(1)
}

// haltBridge stops DPI output and disconnects the bridge.
func haltBridge() {
	brg := dsiBridgeHW()
	brg.SetDPI_MISC_CONFIG_DPI_EN(0)
	brg.SetEN_DSI_EN(0)
}

// StopVideo lets the current frame finish, halts DPI video generation, and
// returns the DSI Host to Command Mode.
func (d *DSI) StopVideo() error {
	if !d.inited {
		return ErrDSINotInitialized
	}
	dsiBridgeHW().SetINT_ENA_UNDERRUN(0) // The bridge runs dry after the last frame.

	// The ISR starts no more frames. The channel cannot be disabled during a
	// frame: it waits for the bridge handshake forever once the bridge is off.
	d.running.Store(false)
	d.pendingFB.Store(0)
	deadline := time.Now().Add(dsiFrameTimeout)
	for gdmaBusy() && !time.Now().After(deadline) {
		gosched()
	}

	haltBridge()
	dsiHostHW().SetMODE_CFG_CMD_VIDEO_MODE(1)
	if gdmaBusy() {
		return ErrDSIDMAStopTimeout
	}
	return nil
}

// SwapFramebuffer flushes next from CPU caches, queues it for the next frame
// boundary, and waits until the DMA has left the old framebuffer. Other
// goroutines run while it waits.
func (d *DSI) SwapFramebuffer(next []byte) error {
	if !d.inited || !d.running.Load() {
		return ErrDSINotInitialized
	}
	addr, err := d.framebufferAddr(next)
	if err != nil {
		return err
	}

	CacheWriteBack(addr, uintptr(d.frameBytes))
	d.pendingFB.Store(addr)

	deadline := time.Now().Add(dsiFrameTimeout)
	for d.pendingFB.Load() != 0 {
		if d.faultStreak.Load() >= dsiMaxFaultStreak {
			d.pendingFB.Store(0)
			return ErrDSIDMAFault
		}
		// If the swap fails here, the ISR took the framebuffer after the check above.
		if time.Now().After(deadline) && d.pendingFB.CompareAndSwap(addr, 0) {
			return ErrDSISwapTimeout
		}
		gosched()
	}
	return nil
}

// FrameCount returns the monotonic count of completed DMA frames.
func (d *DSI) FrameCount() uint32 { return d.frames.Load() }

// UnderrunCount returns the number of MIPI_DSI_BRIDGE FIFO underrun interrupts.
func (d *DSI) UnderrunCount() uint32 { return d.underruns.Load() }

// DMAFaultCount returns the number of frames that ended with a DMA bus error.
func (d *DSI) DMAFaultCount() uint32 { return d.dmaFaults.Load() }

// handleDSIDMAIRQ starts the next frame whenever the channel has stopped, and
// applies a queued SwapFramebuffer.
func handleDSIDMAIRQ(interrupt.Interrupt) {
	ch := &gdmaHW().CH[0]
	status := ch.INTSTATUS0.Get()
	ch.INTCLEAR0.Set(status)

	d := activeESP32P4DSI
	// The channel raises another interrupt when it stops, so a busy channel is
	// not a lost frame.
	if d == nil || !d.running.Load() || gdmaBusy() {
		return
	}

	if status&gdmaIntErrors != 0 {
		d.dmaFaults.Add(1)
		haltBridge() // The bridge lost its place in the frame.
		// A framebuffer that always faults would keep the CPU in this ISR.
		if d.faultStreak.Add(1) < dsiMaxFaultStreak {
			d.launch()
		}
		return
	}
	if status&gdmaIntDone != 0 {
		d.faultStreak.Store(0)
		d.frames.Add(1)
	}
	if next := d.pendingFB.Load(); next != 0 {
		d.activeFB = next
	}
	gdmaStart(d.activeFB)
	d.pendingFB.Store(0) // Only now is the old framebuffer free.
}

// handleDSIBridgeIRQ clears and counts MIPI_DSI_BRIDGE FIFO underrun events.
func handleDSIBridgeIRQ(interrupt.Interrupt) {
	brg := dsiBridgeHW()
	if brg.GetINT_ST_UNDERRUN() != 0 {
		brg.SetINT_CLR_UNDERRUN(1)
		if d := activeESP32P4DSI; d != nil {
			d.underruns.Add(1)
		}
	}
}
