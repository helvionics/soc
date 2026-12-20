// Package ringbuf provides a lock-free single-producer/single-consumer byte ring buffer
// shared across out-of-tree SoC UART drivers.
package ringbuf

import "runtime/volatile"

const (
	// Size is the capacity in bytes of a RingBuffer.
	Size       = 64
	bufferSize = Size
)

// RingBuffer is a fixed-size byte ring buffer safe for ISR producer / task consumer use.
type RingBuffer struct {
	rxbuffer [bufferSize]volatile.Register8
	head     volatile.Register8
	tail     volatile.Register8
}

// New returns a new empty RingBuffer.
func New() *RingBuffer {
	return &RingBuffer{}
}

// Used returns how many bytes in the buffer have been used.
func (rb *RingBuffer) Used() uint8 {
	return uint8(rb.head.Get() - rb.tail.Get())
}

// Put stores a byte in the buffer. If the buffer is already full, returns false.
func (rb *RingBuffer) Put(val byte) bool {
	if rb.Used() != bufferSize {
		rb.head.Set(rb.head.Get() + 1)
		rb.rxbuffer[rb.head.Get()%bufferSize].Set(val)
		return true
	}
	return false
}

// Get returns a byte from the buffer. If the buffer is empty, returns (0, false).
func (rb *RingBuffer) Get() (byte, bool) {
	if rb.Used() != 0 {
		rb.tail.Set(rb.tail.Get() + 1)
		return rb.rxbuffer[rb.tail.Get()%bufferSize].Get(), true
	}
	return 0, false
}

// Clear resets the state of the buffer.
func (rb *RingBuffer) Clear() {
	rb.head.Set(0)
	rb.tail.Set(0)
}
