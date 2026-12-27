//go:build soc.rp2040 || soc.rp2350

package rp2

import (
	"math/bits"
	"runtime/interrupt"
	"sync/atomic"

	rp "go.helvionics.tech/soc/mcu/raspberrypi/rp2/reg"
)

const (
	rp2MaxDMAChannels = 16
	dmaTimeoutUs      = uint64(2_000_000)
)

var (
	dmaIRQInit atomic.Bool
	dmaDone    [rp2MaxDMAChannels]atomic.Uint32
)

func ensureDMAIRQ() {
	if dmaIRQInit.CompareAndSwap(false, true) {
		interrupt.New(rp.IRQ_DMA_IRQ_0, handleDMAIRQ).Enable()
	}
}

func handleDMAIRQ(interrupt.Interrupt) {
	status := rp.DMA.INTS0.Get()
	if status == 0 {
		return
	}
	// Write-1-to-clear acknowledged DMA IRQ0 channels.
	rp.DMA.INTS0.Set(status)
	for m := status; m != 0; {
		ch := bits.TrailingZeros32(m)
		m &^= uint32(1) << uint(ch)
		if ch < rp2MaxDMAChannels {
			dmaDone[ch].Store(1)
		}
	}
}

// prepareDMAChannel clears any stale interrupt status and enables DMA_IRQ_0
// for the given channel before triggering it.
func prepareDMAChannel(channel uint32) {
	ensureDMAIRQ()
	mask := uint32(1) << channel
	dmaDone[channel].Store(0)
	rp.DMA.INTS0.Set(mask)
	rp.DMA.INTE0.SetBits(mask)
}

// waitDMAChannel yields the calling goroutine until the DMA channel completes,
// reports a bus error, or times out.
func waitDMAChannel(ch *dmaChannel, channel uint32) error {
	deadline := Ticks() + dmaTimeoutUs
	for {
		ctrl := ch.CTRL_TRIG.Get()
		if ctrl&dmaErrorBits != 0 {
			abortSPITransfer(ch, channel)
			return ErrSPIDMA
		}
		if dmaDone[channel].Swap(0) != 0 || ctrl&rp.DMA_CH0_CTRL_TRIG_BUSY == 0 {
			return nil
		}
		if Ticks() >= deadline {
			abortSPITransfer(ch, channel)
			return ErrSPITimeout
		}
		gosched()
	}
}
