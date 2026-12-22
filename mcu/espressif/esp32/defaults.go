package esp32

import (
	"errors"
	"runtime"
)

var errNoByte = errors.New("esp32: no byte read")

func gosched() {
	runtime.Gosched()
}

func flashInRange(off, n, size int64) bool {
	return off >= 0 && n >= 0 && off <= size && n <= size-off
}
