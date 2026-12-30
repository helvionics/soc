//go:build soc.esp32p4

package esp32

import (
	"device/riscv"
	"errors"
	"runtime/interrupt"
	"runtime/volatile"
	"unsafe"

	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

// DW-GDMA (DesignWare AXI DMA) channels for ESP32-P4 media bridges:
//   - Channel 0 (CH1_EN): MIPI DSI bridge (M2P, LLI mode, peripheral 0).
//   - Channel 1 (CH2_EN): MIPI CSI bridge (P2M, contiguous mode, peripheral 1).
//
// Reference: ESP-IDF components/hal/esp32p4/include/hal/dw_gdma_ll.h,
// components/esp_lcd/dsi/esp_lcd_panel_dpi.c, and
// components/esp_driver_cam/csi/src/esp_cam_ctlr_csi.c.

var errGDMAReset = errors.New("gdma: DW-GDMA reset timeout")

const (
	gdmaBase         = 0x50081000
	gdmaReset0       = gdmaBase + 0x58
	csiBridgeMemBase = 0x50104000 // CSI bridge pixel FIFO
	dsiBridgeMemBase = 0x50105000 // DSI bridge pixel FIFO

	gdmaMasterBridge = 0 // AXI master port that reaches DSI and CSI bridges
	gdmaMasterMem    = 1 // AXI master port that reaches L2MEM and PSRAM

	// DSI (CH0): memory to bridge, incrementing source, fixed destination,
	// 64-bit transfers, bursts of 512 (source) and 256 (destination) items.
	gdmaDSICtl0 = gdmaMasterMem<<0 | gdmaMasterBridge<<2 | 0<<4 | 1<<6 | 3<<8 | 3<<11 | 8<<14 | 7<<18

	// DSI (CH0): AXI burst length 16 in both directions, last LLI item.
	// IOC_BLKTFR (bit 26) stays clear: with it set, the bridge underruns once per frame.
	gdmaDSICtl1  = 1<<6 | 15<<7 | 1<<15 | 15<<16 | 1<<30
	gdmaLLIValid = 1 << 31

	gdmaDSICfg0 = 3<<0 | 3<<2 // Link-list driven source and destination.

	// DSI (CH0): DMA is the flow controller (TT_FC=1), hardware handshake with
	// peripheral 0 (DSI), priority 1, 5 outstanding reads and 2 outstanding writes.
	gdmaDSICfg1 = 1<<0 | 1<<17 | (5-1)<<23 | (2-1)<<27

	// CSI (CH1): bridge to memory, fixed source, incrementing destination,
	// 64-bit transfers, bursts of 512 items on both sides.
	gdmaCSICtl0 = gdmaMasterBridge<<0 | gdmaMasterMem<<2 | 1<<4 | 0<<6 | 3<<8 | 3<<11 | 8<<14 | 8<<18

	// CSI (CH1): AXI burst length 16 in both directions (contiguous block mode).
	gdmaCSICtl1 = 1<<6 | 15<<7 | 1<<15 | 15<<16

	gdmaCSICfg0 = 0 // Contiguous block transfer on both source and destination.

	// CSI (CH1): source peripheral is flow controller (TT_FC=4, P2M_SRC),
	// hardware handshake with peripheral 1 (CSI), priority 1, 5 outstanding reads/writes.
	gdmaCSICfg1 = 4<<0 | 1<<7 | 1<<17 | (5-1)<<23 | (5-1)<<27

	gdmaIntDone   = 1 << 1
	gdmaIntErrors = 0x1FF << 5 // Decode, slave and link-list errors (bits 5..13).

	// gdmaNonCacheableOff maps an L2MEM address to its non-cacheable alias.
	gdmaNonCacheableOff = 0x40000000

	gdmaPollLimit = 1_000_000
)

// gdmaLLI is the hardware layout of a 64-byte link-list item.
type gdmaLLI struct {
	sarLo, sarHi     volatile.Register32
	darLo, darHi     volatile.Register32
	blockTS, _       volatile.Register32
	llpLo, llpHi     volatile.Register32
	ctlLo, ctlHi     volatile.Register32
	sstat, dstat     volatile.Register32
	statLo, statHi   volatile.Register32
	reserved0, resv1 volatile.Register32
}

//go:align 64
var gdmaFrameItem gdmaLLI

// gdmaFrame returns the non-cacheable alias of the frame item, so that the DMA
// always reads what the CPU wrote.
func gdmaFrame() *gdmaLLI {
	return (*gdmaLLI)(unsafe.Pointer(uintptr(unsafe.Pointer(&gdmaFrameItem)) + gdmaNonCacheableOff))
}

// gdmaHW returns the register block from a constant address. The package-level
// esp.DMA pointer lives in .data, whose L1 cache line can be lost during large
// memory fills on this chip.
func gdmaHW() *esp.DMA_Type {
	return (*esp.DMA_Type)(unsafe.Pointer(uintptr(gdmaBase)))
}

var (
	gdmaReady    bool
	gdmaIRQWired bool
)

// gdmaInit enables and resets the controller once. It must run before the DSI
// or CSI bridge is configured, and never again: a later reset breaks the
// handshake between an active bridge and the DMA.
func gdmaInit() error {
	if gdmaReady {
		return nil
	}
	esp.HP_SYS.SetPERI_MEM_CLK_FORCE_ON_GDMA_MEM_CLK_FORCE_ON(1) // Register access faults without it.
	esp.HP_SYS_CLKRST.SetSOC_CLK_CTRL0_GDMA_CPU_CLK_EN(1)
	esp.HP_SYS_CLKRST.SetSOC_CLK_CTRL1_GDMA_SYS_CLK_EN(1)
	esp.HP_SYS_CLKRST.SetHP_RST_EN0_RST_EN_GDMA(1)
	esp.HP_SYS_CLKRST.SetHP_RST_EN0_RST_EN_GDMA(0)
	riscv.Fence()
	for range 32 { // Let the clock settle before the first register access.
		riscv.Asm("nop")
	}

	// The generated RESET0 setter faults on this chip, so write it directly.
	reset := (*volatile.Register32)(unsafe.Pointer(uintptr(gdmaReset0)))
	reset.Set(1)
	for i := 0; reset.Get() != 0; i++ {
		if i == gdmaPollLimit {
			return errGDMAReset
		}
	}
	gdmaHW().SetCFG0_DMAC_EN(1)
	gdmaHW().SetCFG0_INT_EN(1)
	gdmaReady = true
	return nil
}

// gdmaWireIRQ routes IRQ_DMA to CPUInterruptFromDMA once.
func gdmaWireIRQ() {
	if !gdmaIRQWired {
		esp.INTERRUPT_CORE0.CORE_0_INTR_MAP[esp.IRQ_DMA].Set(CPUInterruptFromDMA + esp.CLICExtIntrNumOffset)
		interrupt.New(CPUInterruptFromDMA, handleGDMAIRQ).Enable()
		gdmaIRQWired = true
	}
}

// handleGDMAIRQ dispatches DW-GDMA interrupts to the active channel handlers.
// Because ESP32-P4 CLIC interrupts are edge-triggered and CH0 (DSI) and CH1 (CSI)
// share IRQ_DMA, loop until INTSTATUS0 drains to zero so the IRQ line deasserts
// and the next completion produces a fresh rising edge.
func handleGDMAIRQ(interrupt.Interrupt) {
	hw := gdmaHW()
	for range 8 {
		st := hw.INTSTATUS0.Get()
		if st == 0 {
			return
		}
		if st&(1<<0) != 0 {
			handleDSIDMAIRQ()
		}
		if st&(1<<1) != 0 {
			handleCSIDMAIRQ()
		}
		if st&(1<<16) != 0 {
			hw.COMMONREG_INTCLEAR0.Set(0xFFFFFFFF)
		}
	}
}

// gdmaConfigure programs DW-GDMA channel 0 (DSI) for frames of the given number
// of 64-bit words.
func gdmaConfigure(words uint32) {
	// Drop the dirty line left by the .bss clear. Written back later, it would
	// overwrite the item with zeros.
	addr := uintptr(unsafe.Pointer(&gdmaFrameItem))
	CacheWriteBack(addr, unsafe.Sizeof(gdmaFrameItem))
	CacheInvalidateL1(addr, unsafe.Sizeof(gdmaFrameItem))

	item := gdmaFrame()
	item.sarHi.Set(0)
	item.darLo.Set(dsiBridgeMemBase)
	item.darHi.Set(0)
	item.blockTS.Set(words - 1)
	item.llpLo.Set(gdmaMasterMem)
	item.llpHi.Set(0)
	item.ctlLo.Set(gdmaDSICtl0)

	ch := &gdmaHW().CH[0]
	ch.CTL0.Set(gdmaDSICtl0)
	ch.CTL1.Set(gdmaDSICtl1)
	ch.CFG0.Set(gdmaDSICfg0)
	ch.CFG1.Set(gdmaDSICfg1)
	ch.LLP1.Set(0)
	// ESP-IDF enables every source. The handshake needs them.
	ch.INTSTATUS_ENABLE0.Set(0xFFFFFFFF)
	ch.INTSIGNAL_ENABLE0.Set(0xFFFFFFFF)
	ch.INTCLEAR0.Set(0xFFFFFFFF)
}

// gdmaStart sends the DSI frame at src on channel 0. The channel must be
// stopped, because writing LLP0 of an enabled channel faults.
func gdmaStart(src uintptr) {
	item := gdmaFrame()
	item.sarLo.Set(uint32(src))
	item.ctlHi.Set(gdmaDSICtl1 | gdmaLLIValid) // The DMA clears VALID after each frame.
	riscv.Fence()
	hw := gdmaHW()
	hw.CH[0].LLP0.Set(uint32(uintptr(unsafe.Pointer(&gdmaFrameItem))) | gdmaMasterMem)
	hw.CHEN0.Set(esp.DMA_CHEN0_CH1_EN | esp.DMA_CHEN0_CH1_EN_WE)
	riscv.Fence()
}

func gdmaBusy() bool {
	return gdmaHW().CHEN0.HasBits(esp.DMA_CHEN0_CH1_EN)
}

// gdmaCSIConfigure programs DW-GDMA channel 1 (CSI) for contiguous P2M frame
// transfers from MIPI_CSI_BRIDGE.
func gdmaCSIConfigure(words uint32) {
	ch := &gdmaHW().CH[1]
	ch.SAR0.Set(csiBridgeMemBase)
	ch.SAR1.Set(0)
	ch.DAR1.Set(0)
	ch.BLOCK_TS0.Set(words - 1)
	ch.CTL0.Set(gdmaCSICtl0)
	ch.CTL1.Set(gdmaCSICtl1)
	ch.CFG0.Set(gdmaCSICfg0)
	ch.CFG1.Set(gdmaCSICfg1)
	ch.INTSTATUS_ENABLE0.Set(0xFFFFFFFF)
	ch.INTSIGNAL_ENABLE0.Set(0xFFFFFFFF)
	ch.INTCLEAR0.Set(0xFFFFFFFF)
}

// gdmaCSIStart arms DW-GDMA channel 1 to receive one frame into dst.
func gdmaCSIStart(dst uintptr) {
	hw := gdmaHW()
	hw.CH[1].DAR0.Set(uint32(dst))
	riscv.Fence()
	hw.CHEN0.Set(esp.DMA_CHEN0_CH2_EN | esp.DMA_CHEN0_CH2_EN_WE)
	riscv.Fence()
}

// gdmaCSIStop disables DW-GDMA channel 1.
func gdmaCSIStop() {
	gdmaHW().CHEN0.Set(esp.DMA_CHEN0_CH2_EN_WE)
	riscv.Fence()
}

func gdmaCSIBusy() bool {
	return gdmaHW().CHEN0.HasBits(esp.DMA_CHEN0_CH2_EN)
}
