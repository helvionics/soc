//go:build soc.esp32p4

package esp32

import (
	"device/riscv"
	"errors"
	"runtime/volatile"
	"unsafe"

	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

// DW-GDMA (DesignWare AXI DMA) channel 0, which feeds frames to the MIPI DSI
// bridge. One link-list item describes the whole frame.
//
// Reference: ESP-IDF components/esp_hal_dma/esp32p4/include/hal/dw_gdma_ll.h
// and components/esp_lcd/dsi/esp_lcd_panel_dpi.c.

var errGDMAReset = errors.New("dsi: DW-GDMA reset timeout")

const (
	gdmaBase         = 0x50081000
	gdmaReset0       = gdmaBase + 0x58
	dsiBridgeMemBase = 0x50105000 // DSI bridge pixel FIFO

	gdmaMasterDSI = 0 // AXI master port that reaches the DSI bridge
	gdmaMasterMem = 1 // AXI master port that reaches L2MEM and PSRAM

	// Memory to bridge: incrementing source, fixed destination, 64-bit
	// transfers, bursts of 512 (source) and 256 (destination) items.
	gdmaCtl0 = gdmaMasterMem<<0 | gdmaMasterDSI<<2 | 0<<4 | 1<<6 | 3<<8 | 3<<11 | 8<<14 | 7<<18

	// AXI burst length 16 in both directions, last item. IOC_BLKTFR (bit 26)
	// stays clear: with it set, the bridge underruns once per frame.
	gdmaCtl1     = 1<<6 | 15<<7 | 1<<15 | 15<<16 | 1<<30
	gdmaLLIValid = 1 << 31

	gdmaCfg0 = 3<<0 | 3<<2 // Link-list driven source and destination.

	// DMA is the flow controller, hardware handshake with peripheral 0 (DSI),
	// priority 1, 5 outstanding reads and 2 outstanding writes.
	gdmaCfg1 = 1<<0 | 1<<17 | (5-1)<<23 | (2-1)<<27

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

var gdmaReady bool

// gdmaInit enables and resets the controller once. It must run before the DSI
// bridge is configured, and never again: a later reset breaks the handshake
// between the bridge and the DMA.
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

// gdmaConfigure programs the stopped channel for frames of the given number of
// 64-bit words.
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
	item.ctlLo.Set(gdmaCtl0)

	ch := &gdmaHW().CH[0]
	ch.CTL0.Set(gdmaCtl0)
	ch.CTL1.Set(gdmaCtl1)
	ch.CFG0.Set(gdmaCfg0)
	ch.CFG1.Set(gdmaCfg1)
	ch.LLP1.Set(0)
	// ESP-IDF enables every source. The handshake needs them.
	ch.INTSTATUS_ENABLE0.Set(0xFFFFFFFF)
	ch.INTSIGNAL_ENABLE0.Set(0xFFFFFFFF)
	ch.INTCLEAR0.Set(0xFFFFFFFF)
}

// gdmaStart sends the frame at src. The channel must be stopped, because
// writing LLP0 of an enabled channel faults.
func gdmaStart(src uintptr) {
	item := gdmaFrame()
	item.sarLo.Set(uint32(src))
	item.ctlHi.Set(gdmaCtl1 | gdmaLLIValid) // The DMA clears VALID after each frame.
	riscv.Fence()
	hw := gdmaHW()
	hw.CH[0].LLP0.Set(uint32(uintptr(unsafe.Pointer(&gdmaFrameItem))) | gdmaMasterMem)
	hw.CHEN0.Set(esp.DMA_CHEN0_CH1_EN | esp.DMA_CHEN0_CH1_EN_WE)
	riscv.Fence()
}

func gdmaBusy() bool {
	return gdmaHW().CHEN0.HasBits(esp.DMA_CHEN0_CH1_EN)
}
