//go:build soc.esp32s3

package esp32

import (
	"errors"
	"runtime"
	"runtime/interrupt"
	"sync/atomic"
	"time"
	"unsafe"

	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

const (
	// Free level-1 Xtensa CPU interrupt shared by SPI2 and SPI3 TRANS_DONE.
	cpuInterruptFromSPI = 9

	// GDMA channels reserved for SPI2 and SPI3 (channel 0 is used by I2S0).
	gdmaChSPI2 = 1
	gdmaChSPI3 = 2

	// ESP32-S3 GDMA peripheral selection IDs (IDF soc/esp32s3/include/soc/gdma_channel.h).
	gdmaPeriSPI2 = 0
	gdmaPeriSPI3 = 1

	spiS3DefaultDMAThreshold = 32
	spiS3DMAMaxChunk         = 4032

	s3DMADescOwner   = uint32(1 << 31)
	s3DMADescSucEOF  = uint32(1 << 30)
	s3DMAInSucEOFBit = uint32(1 << 1)

	// ESP32-S3 internal DRAM range directly accessible by GDMA without cache sync.
	s3DRAMStart = uintptr(0x3FC8_0000)
	s3DRAMEnd   = uintptr(0x3FD0_0000)

	spiS3DMATimeout = 2 * time.Second
)

var ErrSPIDMATimeout = errors.New("esp32s3: spi dma timeout")

type s3DMADesc struct {
	dw0  uint32 // [11:0] size, [23:12] length, [30] suc_eof, [31] owner
	buf  uint32 // internal DRAM buffer address
	next uint32 // next descriptor address (0 = end)
}

var (
	spiS3DMAInit atomic.Bool
	spiS3Done    [2]atomic.Uint32 // [0] = SPI2, [1] = SPI3
	spiS3TxDesc  [2]s3DMADesc
	spiS3RxDesc  [2]s3DMADesc
)

func isS3InternalDRAM(b []byte) bool {
	if len(b) == 0 {
		return true
	}
	start := uintptr(unsafe.Pointer(&b[0]))
	end := start + uintptr(len(b))
	return start >= s3DRAMStart && end <= s3DRAMEnd
}

func initSPIS3DMA() {
	if !spiS3DMAInit.CompareAndSwap(false, true) {
		return
	}
	if esp.SYSTEM.GetPERIP_CLK_EN1_DMA_CLK_EN() == 0 {
		esp.SYSTEM.SetPERIP_CLK_EN1_DMA_CLK_EN(1)
		esp.SYSTEM.SetPERIP_RST_EN1_DMA_RST(1)
		esp.SYSTEM.SetPERIP_RST_EN1_DMA_RST(0)
	}
	esp.DMA.MISC_CONF.SetBits(esp.DMA_MISC_CONF_CLK_EN)

	esp.INTERRUPT_CORE0.CORE_0_INTR_MAP[esp.IRQ_SPI2].Set(cpuInterruptFromSPI)
	esp.INTERRUPT_CORE0.CORE_0_INTR_MAP[esp.IRQ_SPI3].Set(cpuInterruptFromSPI)
	interrupt.New(cpuInterruptFromSPI, handleSPIS3IRQ).Enable()
}

func handleSPIS3IRQ(interrupt.Interrupt) {
	if esp.SPI2.GetDMA_INT_ST_TRANS_DONE() != 0 {
		esp.SPI2.SetDMA_INT_CLR_TRANS_DONE(1)
		spiS3Done[0].Store(1)
	}
	if esp.SPI3.GetDMA_INT_ST_TRANS_DONE() != 0 {
		esp.SPI3.SetDMA_INT_CLR_TRANS_DONE(1)
		spiS3Done[1].Store(1)
	}
}

func (spi *SPI) tryDMATx(w, r []byte) (bool, error) {
	bus, ok := spi.Bus.(*esp.SPI2_Type)
	if !ok {
		return false, nil
	}
	var slot int
	var chIdx int
	var periSel uint32
	switch bus {
	case esp.SPI2:
		slot = 0
		chIdx = gdmaChSPI2
		periSel = gdmaPeriSPI2
	case esp.SPI3:
		slot = 1
		chIdx = gdmaChSPI3
		periSel = gdmaPeriSPI3
	default:
		return false, nil
	}

	n := len(w)
	if len(r) > n {
		n = len(r)
	}
	thresh := spi.dmaThreshold
	if thresh == 0 {
		thresh = spiS3DefaultDMAThreshold
	}
	if thresh < 0 || n < thresh {
		return false, nil
	}
	if len(w) > 0 && len(r) > 0 && len(w) != len(r) {
		return false, nil
	}
	if !isS3InternalDRAM(w) || !isS3InternalDRAM(r) {
		return false, nil
	}

	initSPIS3DMA()
	return true, spi.dmaTxRxS3(bus, slot, chIdx, periSel, w, r)
}

func waitSPIS3Done(slot int) error {
	deadline := time.Now().Add(spiS3DMATimeout)
	for {
		if spiS3Done[slot].Swap(0) != 0 {
			return nil
		}
		if time.Now().After(deadline) {
			return ErrSPIDMATimeout
		}
		runtime.Gosched()
	}
}

func (spi *SPI) dmaTxRxS3(bus *esp.SPI2_Type, slot, chIdx int, periSel uint32, w, r []byte) error {
	ch := &esp.DMA.CH[chIdx]
	txDesc := &spiS3TxDesc[slot]
	rxDesc := &spiS3RxDesc[slot]

	n := len(w)
	if len(r) > n {
		n = len(r)
	}

	defer func() {
		bus.SetDMA_CONF_DMA_TX_ENA(0)
		bus.SetDMA_CONF_DMA_RX_ENA(0)
		bus.SetUSER_USR_MOSI(1)
		bus.SetUSER_USR_MISO(1)
	}()

	for off := 0; off < n; {
		chunk := n - off
		if chunk > spiS3DMAMaxChunk {
			chunk = spiS3DMAMaxChunk
		}

		// Reset SPI2/3 AFIFOs.
		bus.SetDMA_CONF_DMA_AFIFO_RST(1)
		bus.SetDMA_CONF_DMA_AFIFO_RST(0)
		bus.SetDMA_CONF_BUF_AFIFO_RST(1)
		bus.SetDMA_CONF_BUF_AFIFO_RST(0)
		bus.SetDMA_CONF_RX_AFIFO_RST(1)
		bus.SetDMA_CONF_RX_AFIFO_RST(0)

		if len(r) > 0 {
			rxDesc.dw0 = s3DMADescOwner | uint32(chunk)
			rxDesc.buf = uint32(uintptr(unsafe.Pointer(&r[off])))
			rxDesc.next = 0

			ch.SetIN_CONF0_IN_RST(1)
			ch.SetIN_CONF0_IN_RST(0)
			ch.SetIN_PERI_SEL_PERI_IN_SEL(periSel)
			ch.IN_INT_CLR.Set(0xFFFF_FFFF)

			bus.SetDMA_CONF_RX_EOF_EN(1)
			bus.SetDMA_CONF_DMA_RX_ENA(1)
			bus.SetUSER_USR_MISO(1)

			rxAddr := uint32(uintptr(unsafe.Pointer(rxDesc))) & esp.DMA_CH_IN_LINK_INLINK_ADDR_Msk
			ch.IN_LINK.Set(rxAddr | esp.DMA_CH_IN_LINK_INLINK_START)
		} else {
			bus.SetDMA_CONF_DMA_RX_ENA(0)
			bus.SetUSER_USR_MISO(0)
		}

		if len(w) > 0 {
			txDesc.dw0 = s3DMADescOwner | s3DMADescSucEOF | (uint32(chunk) << 12) | uint32(chunk)
			txDesc.buf = uint32(uintptr(unsafe.Pointer(&w[off])))
			txDesc.next = 0

			ch.SetOUT_CONF0_OUT_RST(1)
			ch.SetOUT_CONF0_OUT_RST(0)
			ch.SetOUT_PERI_SEL_PERI_OUT_SEL(periSel)
			ch.OUT_INT_CLR.Set(0xFFFF_FFFF)

			bus.SetDMA_CONF_DMA_TX_ENA(1)
			bus.SetUSER_USR_MOSI(1)

			txAddr := uint32(uintptr(unsafe.Pointer(txDesc))) & esp.DMA_CH_OUT_LINK_OUTLINK_ADDR_Msk
			ch.OUT_LINK.Set(txAddr | esp.DMA_CH_OUT_LINK_OUTLINK_START)
		} else {
			bus.SetDMA_CONF_DMA_TX_ENA(0)
			bus.SetUSER_USR_MOSI(0)
		}

		spiS3Done[slot].Store(0)
		bus.SetDMA_INT_CLR_TRANS_DONE(1)
		bus.SetDMA_INT_ENA_TRANS_DONE(1)
		bus.SetMS_DLEN_MS_DATA_BITLEN(uint32(chunk)*8 - 1)
		bus.SetCMD_UPDATE(1)
		for bus.GetCMD_UPDATE() != 0 {
		}
		bus.SetCMD_USR(1)

		if err := waitSPIS3Done(slot); err != nil {
			if len(r) > 0 {
				ch.SetIN_LINK_INLINK_STOP(1)
			}
			if len(w) > 0 {
				ch.SetOUT_LINK_OUTLINK_STOP(1)
			}
			return err
		}

		if len(r) > 0 {
			for range 100000 {
				if ch.IN_INT_RAW.Get()&s3DMAInSucEOFBit != 0 {
					break
				}
			}
		}
		off += chunk
	}

	return nil
}
