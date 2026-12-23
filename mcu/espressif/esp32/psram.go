//go:build (soc.esp32 || soc.esp32s3 || soc.esp32p4) && soc.psram

package esp32

import (
	"runtime/volatile"
	"unsafe"
)

var (
	psramReady      uint8
	psramInitFailed uint8
	psramInitErr    string
)

//go:extern _spsram
var _spsram [0]byte

//go:extern _epsram
var _epsram [0]byte

//go:extern _psram_start
var _psram_start [0]byte

//go:extern _psram_end
var _psram_end [0]byte

// PSRAM returns a slice covering the remaining external PSRAM after any
// static //go:section .psram variables. Returns nil if none is left.
func PSRAM() []byte {
	if volatile.LoadUint8(&psramReady) == 0 {
		return nil
	}
	start := uintptr(unsafe.Pointer(&_epsram))
	length := int(uintptr(unsafe.Pointer(&_psram_end)) - start)
	if length <= 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(start)), length)
}

func startPSRAM() {
	err := initPSRAM()
	if err == "" {
		err = zeroInitPSRAM()
	}
	if err == "" {
		volatile.StoreUint8(&psramReady, 1)
		return
	}
	if uintptr(unsafe.Pointer(&_epsram)) == uintptr(unsafe.Pointer(&_spsram)) {
		return
	}
	psramInitErr = err
	volatile.StoreUint8(&psramInitFailed, 1)
}

// CheckPSRAM panics if PSRAM initialization failed and the binary places static
// variables in .psram. Call after console initialization so panics are visible.
func CheckPSRAM() {
	checkPSRAM()
}

func checkPSRAM() {
	if volatile.LoadUint8(&psramInitFailed) != 0 {
		panic("PSRAM initialization failed: " + psramInitErr)
	}
}

func psramDeclaredSize() uintptr {
	return uintptr(unsafe.Pointer(&_psram_end)) - uintptr(unsafe.Pointer(&_psram_start))
}

func checkPSRAMSize(chip uintptr) string {
	if chip < psramDeclaredSize() {
		return "the chip is smaller than __psram_size"
	}
	return ""
}

func zeroInitPSRAM() string {
	spsram := uintptr(unsafe.Pointer(&_spsram))
	epsram := uintptr(unsafe.Pointer(&_epsram))
	if epsram <= spsram {
		return ""
	}
	words := unsafe.Slice((*uint32)(unsafe.Pointer(&_spsram)), (epsram-spsram)/4)
	volatile.StoreUint32(&words[0], 0x5A5A5A5A)
	if volatile.LoadUint32(&words[0]) != 0x5A5A5A5A {
		return "read back test failed"
	}
	volatile.StoreUint32(&words[0], 0)
	if volatile.LoadUint32(&words[0]) != 0 {
		return "read back test failed"
	}
	clear(words[1:])
	return ""
}
