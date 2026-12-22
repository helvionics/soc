package ringbuf

import (
	"sync"
	"testing"
)

func TestRingBuffer_Empty(t *testing.T) {
	rb := New()
	if got := rb.Used(); got != 0 {
		t.Fatalf("Used() = %d, want 0", got)
	}
	if b, ok := rb.Get(); ok || b != 0 {
		t.Fatalf("Get() = (%d, %v), want (0, false)", b, ok)
	}
}

func TestRingBuffer_PutGetFIFO(t *testing.T) {
	rb := New()
	for i := range Size {
		if !rb.Put(byte(i)) {
			t.Fatalf("Put(%d) returned false", i)
		}
		if got := rb.Used(); got != uint8(i+1) {
			t.Fatalf("Used() = %d, want %d", got, i+1)
		}
	}

	// Buffer is now full; additional Put must fail without corrupting data.
	if rb.Put(0xFF) {
		t.Fatal("Put on full buffer returned true")
	}
	if got := rb.Used(); got != Size {
		t.Fatalf("Used() = %d, want %d", got, Size)
	}

	for i := range Size {
		b, ok := rb.Get()
		if !ok || b != byte(i) {
			t.Fatalf("Get() #%d = (%d, %v), want (%d, true)", i, b, ok, byte(i))
		}
		if got := rb.Used(); got != uint8(Size-1-i) {
			t.Fatalf("Used() = %d, want %d", got, Size-1-i)
		}
	}

	if _, ok := rb.Get(); ok {
		t.Fatal("Get on empty buffer returned true")
	}
}

func TestRingBuffer_WrapAround(t *testing.T) {
	rb := New()

	// Exercise many wraps across the 64-byte boundary.
	var nextWrite, nextRead byte
	for round := range 50 {
		n := (round*13)%Size + 1
		for range n {
			if !rb.Put(nextWrite) {
				t.Fatalf("round %d: Put failed with Used=%d", round, rb.Used())
			}
			nextWrite++
		}
		for range n {
			b, ok := rb.Get()
			if !ok || b != nextRead {
				t.Fatalf("round %d: Get = (%d, %v), want (%d, true)", round, b, ok, nextRead)
			}
			nextRead++
		}
	}
	if rb.Used() != 0 {
		t.Fatalf("Used() = %d, want 0", rb.Used())
	}
}

func TestRingBuffer_CounterOverflow(t *testing.T) {
	rb := New()
	near := uint32(0xFFFFFFFF - 10)
	rb.head.Store(near)
	rb.tail.Store(near)

	if got := rb.Used(); got != 0 {
		t.Fatalf("Used() = %d, want 0", got)
	}

	for i := range Size * 3 {
		if !rb.Put(byte(i)) {
			t.Fatalf("Put(%d) failed across uint32 wrap", i)
		}
		b, ok := rb.Get()
		if !ok || b != byte(i) {
			t.Fatalf("Get(%d) = (%d, %v), want (%d, true)", i, b, ok, byte(i))
		}
	}
}

func TestRingBuffer_Clear(t *testing.T) {
	rb := New()
	for i := range 20 {
		rb.Put(byte(i))
	}
	rb.Clear()
	if got := rb.Used(); got != 0 {
		t.Fatalf("Used() after Clear = %d, want 0", got)
	}
	if _, ok := rb.Get(); ok {
		t.Fatal("Get() after Clear returned true")
	}
	if !rb.Put(0xAB) {
		t.Fatal("Put() after Clear failed")
	}
	if b, ok := rb.Get(); !ok || b != 0xAB {
		t.Fatalf("Get() after Clear+Put = (%#x, %v), want (0xab, true)", b, ok)
	}
}

func TestRingBuffer_SPSCConcurrent(t *testing.T) {
	const totalBytes = 1 << 18
	rb := New()

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := range totalBytes {
			for !rb.Put(byte(i)) {
			}
		}
	}()

	go func() {
		defer wg.Done()
		for i := range totalBytes {
			var b byte
			var ok bool
			for !ok {
				b, ok = rb.Get()
			}
			if b != byte(i) {
				t.Errorf("byte %d: got %d, want %d", i, b, byte(i))
				return
			}
		}
	}()

	wg.Wait()
	if got := rb.Used(); got != 0 {
		t.Fatalf("Used() after SPSC drain = %d, want 0", got)
	}
}
