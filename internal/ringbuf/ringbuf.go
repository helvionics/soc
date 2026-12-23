// Package ringbuf provides a lock-free single-producer/single-consumer byte ring buffer
// shared across out-of-tree SoC UART drivers.
package ringbuf

import "sync/atomic"

const (
	// Size is the capacity in bytes of a RingBuffer.
	Size       = 64
	bufferSize = Size
	bufferMask = bufferSize - 1
)

// RingBuffer is a fixed-size byte ring buffer safe for a single producer and a
// single consumer (e.g. ISR producer / task consumer or task producer / ISR consumer).
type RingBuffer struct {
	buf  [bufferSize]byte
	head atomic.Uint32
	tail atomic.Uint32
}

// New returns a new empty RingBuffer.
func New() *RingBuffer {
	return &RingBuffer{}
}

// Used returns how many bytes in the buffer have been used.
func (rb *RingBuffer) Used() uint8 {
	return uint8(rb.head.Load() - rb.tail.Load())
}

// Put stores a byte in the buffer. If the buffer is already full, returns false.
func (rb *RingBuffer) Put(val byte) bool {
	head := rb.head.Load()
	tail := rb.tail.Load()
	if head-tail >= bufferSize {
		return false
	}
	rb.buf[head&bufferMask] = val
	rb.head.Store(head + 1)
	return true
}

// Get returns a byte from the buffer. If the buffer is empty, returns (0, false).
func (rb *RingBuffer) Get() (byte, bool) {
	head := rb.head.Load()
	tail := rb.tail.Load()
	if head == tail {
		return 0, false
	}
	val := rb.buf[tail&bufferMask]
	rb.tail.Store(tail + 1)
	return val, true
}

// Clear discards all unread bytes by advancing tail to head.
// Safe to call from consumer context while an ISR concurrently calls Put.
func (rb *RingBuffer) Clear() {
	rb.tail.Store(rb.head.Load())
}
