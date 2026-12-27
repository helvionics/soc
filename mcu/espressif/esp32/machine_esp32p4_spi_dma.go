//go:build soc.esp32p4

package esp32

import (
	"device/riscv"
	"errors"
	"runtime"
	"runtime/interrupt"
	"sync/atomic"
	"time"
	"unsafe"

	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

const (
	// SOC_GDMA_TRIG_PERIPH_SPI2 on ESP32-P4 AXI-GDMA.
	axiDMAPeriSPI2 = 1

	// CLIC CPU interrupt line for SPI2 TRANS_DONE (free slot; 6..9, 11, 16 in use).
	cpuInterruptFromSPI2 = 17

	// ESP32-P4 L1 D-Cache line size is 64 bytes.
	spi2CacheLine           = 64
	spi2DefaultDMAThreshold = 64
	spi2DMAMaxChunk         = 4032 // Multiple of 64 bytes, <= 4092 max descriptor size.

	dmaDescOwner   = uint32(1 << 31)
	dmaDescSucEOF  = uint32(1 << 30)
	dmaInSucEOFBit = uint32(1 << 1)

	spi2DMATimeout = 2 * time.Second
)

var ErrSPIDMATimeout = errors.New("esp32p4: spi dma timeout")

// axiDMADesc is the 12-byte Espressif AXI-GDMA linked-list descriptor.
type axiDMADesc struct {
	dw0  uint32 // [11:0] size, [23:12] length, [30] suc_eof, [31] owner
	buf  uint32 // buffer address
	next uint32 // next descriptor address (0 = end)
}

// Two 64-byte-aligned descriptor slots (TX and RX) so neither shares a cache line.
var spi2DMADescBuf [2*spi2CacheLine + spi2CacheLine]byte

var (
	spi2DMAInit atomic.Bool
	spi2Done    atomic.Uint32
)

func spi2DescPtrs() (txDesc, rxDesc *axiDMADesc) {
	base := uintptr(unsafe.Pointer(&spi2DMADescBuf[0]))
	aligned := (base + spi2CacheLine - 1) &^ (spi2CacheLine - 1)
	txDesc = (*axiDMADesc)(unsafe.Pointer(aligned))
	rxDesc = (*axiDMADesc)(unsafe.Pointer(aligned + spi2CacheLine))
	return txDesc, rxDesc
}

func initSPI2DMA() {
	if !spi2DMAInit.CompareAndSwap(false, true) {
		return
	}
	// Enable AXI-GDMA clock and release reset.
	esp.HP_SYS_CLKRST.SetSOC_CLK_CTRL1_AXI_PDMA_SYS_CLK_EN(1)
	esp.HP_SYS_CLKRST.SetHP_RST_EN1_RST_EN_AXI_PDMA(1)
	esp.HP_SYS_CLKRST.SetHP_RST_EN1_RST_EN_AXI_PDMA(0)
	riscv.Fence()

	// Bind AXI-GDMA channel 0 (IN and OUT) to GPSPI2.
	esp.AXI_DMA.IN_CH[0].SetIN_PERI_SEL_PERI_IN_SEL(axiDMAPeriSPI2)
	esp.AXI_DMA.OUT_CH[0].SetOUT_PERI_SEL_PERI_OUT_SEL(axiDMAPeriSPI2)

	// Wire SPI2 TRANS_DONE interrupt to CLIC.
	esp.SPI2.SetDMA_INT_CLR_TRANS_DONE(1)
	esp.SPI2.SetDMA_INT_ENA_TRANS_DONE(1)
	esp.INTERRUPT_CORE0.CORE_0_INTR_MAP[esp.IRQ_SPI2].Set(cpuInterruptFromSPI2 + esp.CLICExtIntrNumOffset)
	interrupt.New(cpuInterruptFromSPI2, handleSPI2IRQ).Enable()
}

func handleSPI2IRQ(interrupt.Interrupt) {
	esp.SPI2.SetDMA_INT_CLR_TRANS_DONE(1)
	spi2Done.Store(1)
}

func splitRXForDMA64(rxAddr uintptr, length, threshold int) (head, mid, tail int) {
	if length < threshold || threshold <= 0 {
		return length, 0, 0
	}
	if rxAddr&(spi2CacheLine-1) == 0 && length&(spi2CacheLine-1) == 0 {
		return 0, length, 0
	}
	head = int((spi2CacheLine - (rxAddr & (spi2CacheLine - 1))) & (spi2CacheLine - 1))
	if head >= length {
		return length, 0, 0
	}
	rem := length - head
	mid = rem &^ (spi2CacheLine - 1)
	if mid < threshold {
		return length, 0, 0
	}
	tail = rem - mid
	return head, mid, tail
}

func (spi *SPI) tryDMATx(w, r []byte) (bool, error) {
	if spi.Bus != esp.SPI2 {
		return false, nil
	}
	n := len(w)
	if len(r) > n {
		n = len(r)
	}
	thresh := spi.dmaThreshold
	if thresh == 0 {
		thresh = spi2DefaultDMAThreshold
	}
	if thresh < 0 || n < thresh {
		return false, nil
	}
	// If both slices are non-empty and lengths differ, fall back to polled
	// behavior (which pads the shorter slice with zeros / discards extra RX).
	if len(w) > 0 && len(r) > 0 && len(w) != len(r) {
		return false, nil
	}

	initSPI2DMA()

	// TX-only: CacheWriteBack is safe on any alignment.
	if len(r) == 0 {
		return true, spi.dmaTxOnly(w)
	}

	// Full-duplex or RX-only: split unaligned RX edges to polled I/O so
	// CacheInvalidate never discards dirty neighbor data on 64-byte lines.
	rxAddr := uintptr(unsafe.Pointer(&r[0]))
	head, mid, tail := splitRXForDMA64(rxAddr, n, thresh)
	if mid == 0 {
		return false, nil
	}
	if head > 0 {
		var wHead []byte
		if len(w) > 0 {
			wHead = w[:head]
		}
		if err := spi.txPolled(wHead, r[:head]); err != nil {
			return true, err
		}
	}
	var wMid []byte
	if len(w) > 0 {
		wMid = w[head : head+mid]
	}
	if err := spi.dmaTxRx(wMid, r[head:head+mid]); err != nil {
		return true, err
	}
	if tail > 0 {
		var wTail []byte
		if len(w) > 0 {
			wTail = w[head+mid:]
		}
		if err := spi.txPolled(wTail, r[head+mid:]); err != nil {
			return true, err
		}
	}
	return true, nil
}

func (spi *SPI) waitSPI2Done() error {
	deadline := time.Now().Add(spi2DMATimeout)
	for {
		if spi2Done.Swap(0) != 0 {
			return nil
		}
		if time.Now().After(deadline) {
			return ErrSPIDMATimeout
		}
		runtime.Gosched()
	}
}

func (spi *SPI) dmaTxOnly(w []byte) error {
	txDesc, _ := spi2DescPtrs()
	outCh := &esp.AXI_DMA.OUT_CH[0]

	CacheWriteBack(uintptr(unsafe.Pointer(&w[0])), uintptr(len(w)))

	spi.Bus.SetUSER_USR_MOSI(1)
	spi.Bus.SetUSER_USR_MISO(0)
	defer func() {
		spi.Bus.SetDMA_CONF_DMA_TX_ENA(0)
		spi.Bus.SetUSER_USR_MISO(1)
	}()

	for off := 0; off < len(w); {
		chunk := len(w) - off
		if chunk > spi2DMAMaxChunk {
			chunk = spi2DMAMaxChunk
		}

		txDesc.dw0 = dmaDescOwner | dmaDescSucEOF | (uint32(chunk) << 12) | uint32(chunk)
		txDesc.buf = uint32(uintptr(unsafe.Pointer(&w[off])))
		txDesc.next = 0
		CacheWriteBack(uintptr(unsafe.Pointer(txDesc)), spi2CacheLine)
		riscv.Fence()

		// Reset TX DMA channel and SPI2 TX AFIFO.
		outCh.SetOUT_CONF0_OUT_RST(1)
		outCh.SetOUT_CONF0_OUT_RST(0)
		outCh.SetOUT_PERI_SEL_PERI_OUT_SEL(axiDMAPeriSPI2)
		outCh.OUT_INT_CLR.Set(0xFFFF_FFFF)

		spi.Bus.SetDMA_CONF_DMA_AFIFO_RST(1)
		spi.Bus.SetDMA_CONF_DMA_AFIFO_RST(0)
		spi.Bus.SetDMA_CONF_BUF_AFIFO_RST(1)
		spi.Bus.SetDMA_CONF_BUF_AFIFO_RST(0)
		spi.Bus.SetDMA_CONF_DMA_TX_ENA(1)
		spi.Bus.SetDMA_CONF_DMA_RX_ENA(0)

		outCh.SetOUT_LINK2(uint32(uintptr(unsafe.Pointer(txDesc))))
		outCh.SetOUT_LINK1_OUTLINK_START(1)

		spi2Done.Store(0)
		spi.Bus.SetDMA_INT_CLR_TRANS_DONE(1)
		spi.Bus.SetDMA_INT_ENA_TRANS_DONE(1)
		spi.setBitLen(uint32(chunk)*8 - 1)
		spi.Bus.SetCMD_UPDATE(1)
		for spi.Bus.GetCMD_UPDATE() != 0 {
		}
		spi.Bus.SetCMD_USR(1)

		if err := spi.waitSPI2Done(); err != nil {
			outCh.SetOUT_LINK1_OUTLINK_STOP(1)
			return err
		}
		off += chunk
	}
	return nil
}

func (spi *SPI) dmaTxRx(w, r []byte) error {
	txDesc, rxDesc := spi2DescPtrs()
	inCh := &esp.AXI_DMA.IN_CH[0]
	outCh := &esp.AXI_DMA.OUT_CH[0]

	if len(w) > 0 {
		CacheWriteBack(uintptr(unsafe.Pointer(&w[0])), uintptr(len(w)))
	}
	rxBase := uintptr(unsafe.Pointer(&r[0]))
	CacheWriteBack(rxBase, uintptr(len(r)))
	CacheInvalidate(rxBase, uintptr(len(r)))

	defer func() {
		spi.Bus.SetDMA_CONF_DMA_TX_ENA(0)
		spi.Bus.SetDMA_CONF_DMA_RX_ENA(0)
		spi.Bus.SetUSER_USR_MOSI(1)
		spi.Bus.SetUSER_USR_MISO(1)
	}()

	for off := 0; off < len(r); {
		chunk := len(r) - off
		if chunk > spi2DMAMaxChunk {
			chunk = spi2DMAMaxChunk
		}

		// Prepare RX descriptor.
		rxDesc.dw0 = dmaDescOwner | uint32(chunk)
		rxDesc.buf = uint32(uintptr(unsafe.Pointer(&r[off])))
		rxDesc.next = 0
		CacheWriteBack(uintptr(unsafe.Pointer(rxDesc)), spi2CacheLine)

		// Reset RX DMA channel and SPI2 AFIFOs.
		inCh.SetIN_CONF0_IN_RST(1)
		inCh.SetIN_CONF0_IN_RST(0)
		inCh.SetIN_PERI_SEL_PERI_IN_SEL(axiDMAPeriSPI2)
		inCh.IN_INT_CLR.Set(0xFFFF_FFFF)

		spi.Bus.SetDMA_CONF_DMA_AFIFO_RST(1)
		spi.Bus.SetDMA_CONF_DMA_AFIFO_RST(0)
		spi.Bus.SetDMA_CONF_BUF_AFIFO_RST(1)
		spi.Bus.SetDMA_CONF_BUF_AFIFO_RST(0)
		spi.Bus.SetDMA_CONF_RX_AFIFO_RST(1)
		spi.Bus.SetDMA_CONF_RX_AFIFO_RST(0)
		spi.Bus.SetDMA_CONF_RX_EOF_EN(1)
		spi.Bus.SetDMA_CONF_DMA_RX_ENA(1)
		spi.Bus.SetUSER_USR_MISO(1)

		if len(w) > 0 {
			txDesc.dw0 = dmaDescOwner | dmaDescSucEOF | (uint32(chunk) << 12) | uint32(chunk)
			txDesc.buf = uint32(uintptr(unsafe.Pointer(&w[off])))
			txDesc.next = 0
			CacheWriteBack(uintptr(unsafe.Pointer(txDesc)), spi2CacheLine)

			outCh.SetOUT_CONF0_OUT_RST(1)
			outCh.SetOUT_CONF0_OUT_RST(0)
			outCh.SetOUT_PERI_SEL_PERI_OUT_SEL(axiDMAPeriSPI2)
			outCh.OUT_INT_CLR.Set(0xFFFF_FFFF)

			spi.Bus.SetUSER_USR_MOSI(1)
			spi.Bus.SetDMA_CONF_DMA_TX_ENA(1)

			riscv.Fence()
			inCh.SetIN_LINK2(uint32(uintptr(unsafe.Pointer(rxDesc))))
			inCh.SetIN_LINK1_INLINK_START(1)
			outCh.SetOUT_LINK2(uint32(uintptr(unsafe.Pointer(txDesc))))
			outCh.SetOUT_LINK1_OUTLINK_START(1)
		} else {
			spi.Bus.SetUSER_USR_MOSI(0)
			spi.Bus.SetDMA_CONF_DMA_TX_ENA(0)

			riscv.Fence()
			inCh.SetIN_LINK2(uint32(uintptr(unsafe.Pointer(rxDesc))))
			inCh.SetIN_LINK1_INLINK_START(1)
		}

		spi2Done.Store(0)
		spi.Bus.SetDMA_INT_CLR_TRANS_DONE(1)
		spi.Bus.SetDMA_INT_ENA_TRANS_DONE(1)
		spi.setBitLen(uint32(chunk)*8 - 1)
		spi.Bus.SetCMD_UPDATE(1)
		for spi.Bus.GetCMD_UPDATE() != 0 {
		}
		spi.Bus.SetCMD_USR(1)

		if err := spi.waitSPI2Done(); err != nil {
			inCh.SetIN_LINK1_INLINK_STOP(1)
			if len(w) > 0 {
				outCh.SetOUT_LINK1_OUTLINK_STOP(1)
			}
			return err
		}

		// Ensure final RX DMA write beats have landed in memory before invalidating cache.
		for range 100000 {
			if inCh.IN_INT_RAW.Get()&dmaInSucEOFBit != 0 {
				break
			}
		}
		off += chunk
	}

	CacheInvalidate(rxBase, uintptr(len(r)))
	return nil
}
