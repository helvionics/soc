//go:build soc.sam

package sam

import "go.helvionics.tech/soc/internal/ringbuf"

// RingBuffer is a lock-free byte ring buffer for UART RX.
type RingBuffer = ringbuf.RingBuffer

// NewRingBuffer returns a new empty RingBuffer.
func NewRingBuffer() *RingBuffer { return ringbuf.New() }

const bufferSize = ringbuf.Size
