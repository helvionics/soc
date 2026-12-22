//go:build cortexm

// Package cortexm has the Cortex-M core support that the SoC packages share.
package cortexm

import (
	"device/arm"
	"runtime/volatile"
	"unsafe"
)

// Cortex-M7 cache registers, ARMv7-M Architecture Reference Manual B3.2.2 and
// B3.2.4.
var (
	scbCCSIDR  = (*volatile.Register32)(unsafe.Pointer(uintptr(0xE000ED80))) // Cache Size ID
	scbCSSELR  = (*volatile.Register32)(unsafe.Pointer(uintptr(0xE000ED84))) // Cache Size Selection
	scbICIALLU = (*volatile.Register32)(unsafe.Pointer(uintptr(0xE000EF50))) // Invalidate I-cache
	scbDCISW   = (*volatile.Register32)(unsafe.Pointer(uintptr(0xE000EF60))) // Invalidate D-cache line by set/way
	scbDCCISW  = (*volatile.Register32)(unsafe.Pointer(uintptr(0xE000EF74))) // Clean and invalidate D-cache line by set/way
)

// EnableICache invalidates and enables the L1 instruction cache, unless it is
// already enabled.
func EnableICache() {
	if arm.SCB.CCR.HasBits(arm.SCB_CCR_IC) {
		return
	}
	arm.DSB()
	arm.ISB()
	scbICIALLU.Set(0)
	arm.DSB()
	arm.ISB()
	arm.SCB.CCR.SetBits(arm.SCB_CCR_IC)
	arm.DSB()
	arm.ISB()
}

// DisableICache disables and invalidates the L1 instruction cache.
func DisableICache() {
	if !arm.SCB.CCR.HasBits(arm.SCB_CCR_IC) {
		return
	}
	arm.DSB()
	arm.ISB()
	arm.SCB.CCR.ClearBits(arm.SCB_CCR_IC)
	scbICIALLU.Set(0)
	arm.DSB()
	arm.ISB()
}

// EnableDCache invalidates and enables the L1 data cache, unless it is already
// enabled.
func EnableDCache() {
	if arm.SCB.CCR.HasBits(arm.SCB_CCR_DC) {
		return
	}
	scbCSSELR.Set(0) // L1 data cache
	arm.DSB()
	ccsidr := scbCCSIDR.Get()
	lastSet, lastWay := ccsidr>>13&0x7FFF, ccsidr>>3&0x3FF
	for set := uint32(0); set <= lastSet; set++ {
		for way := uint32(0); way <= lastWay; way++ {
			scbDCISW.Set(dcacheLine(set, way))
		}
	}
	arm.DSB()
	arm.SCB.CCR.SetBits(arm.SCB_CCR_DC)
	arm.DSB()
	arm.ISB()
}

// Not on the stack, because the stack can be in the cache lines that
// DisableDCache cleans.
var flushLastSet, flushLastWay, flushSet, flushWay volatile.Register32

// DisableDCache disables the L1 data cache and writes its content to memory.
func DisableDCache() {
	if !arm.SCB.CCR.HasBits(arm.SCB_CCR_DC) {
		return
	}
	scbCSSELR.Set(0) // L1 data cache
	arm.DSB()
	arm.SCB.CCR.ClearBits(arm.SCB_CCR_DC)
	arm.DSB()
	flushLastSet.Set(scbCCSIDR.Get() >> 13 & 0x7FFF)
	flushLastWay.Set(scbCCSIDR.Get() >> 3 & 0x3FF)
	for flushSet.Set(0); flushSet.Get() <= flushLastSet.Get(); flushSet.Set(flushSet.Get() + 1) {
		for flushWay.Set(0); flushWay.Get() <= flushLastWay.Get(); flushWay.Set(flushWay.Get() + 1) {
			scbDCCISW.Set(dcacheLine(flushSet.Get(), flushWay.Get()))
		}
	}
	arm.DSB()
	arm.ISB()
}

// dcacheLine returns the set/way operand for the 4-way Cortex-M7 data cache with
// its 32 byte lines.
func dcacheLine(set, way uint32) uint32 { return way<<30 | set<<5 }
