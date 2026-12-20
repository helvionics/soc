//go:build soc.rp2040 || soc.rp2350

package rp2

import "github.com/helvionics/soc/internal/ringbuf"

// RingBuffer is a lock-free byte ring buffer for UART RX.
type RingBuffer = ringbuf.RingBuffer

// NewRingBuffer returns a new empty RingBuffer.
func NewRingBuffer() *RingBuffer { return ringbuf.New() }

const bufferSize = ringbuf.Size
