//go:build soc.nrf52832 || soc.nrf52833 || soc.nrf52840

package nrf52

import "github.com/helvionics/soc/internal/ringbuf"

// RingBuffer is a lock-free byte ring buffer for UART RX.
type RingBuffer = ringbuf.RingBuffer

// NewRingBuffer returns a new empty RingBuffer.
func NewRingBuffer() *RingBuffer { return ringbuf.New() }

const bufferSize = ringbuf.Size
