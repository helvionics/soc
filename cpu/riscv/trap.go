//go:build tinygo.riscv

// Package riscv has the RISC-V trap handling that the SoC packages share.
package riscv

import (
	"device/riscv"
	_ "unsafe"
)

// InterruptController is the part of the trap handler that depends on the
// interrupt controller of the chip.
type InterruptController interface {
	// Number returns the CPU interrupt number for mcause, or 0 if the
	// controller has no such interrupt.
	Number(mcause uintptr) uint32

	// Mask stops interrupt num from firing again and returns its priority.
	Mask(num uint32) (priority uint32)

	// Clear acknowledges interrupt num.
	Clear(num uint32)

	// Handle calls the handlers of interrupt num. Other interrupts are enabled
	// and can nest.
	Handle(num uint32)

	// Unmask restores the priority that Mask returned.
	Unmask(num, priority uint32)

	// ReturnCause returns the value mcause must have for mret.
	ReturnCause(mcause uintptr) uintptr
}

// HandleTrap handles the current interrupt or exception. Call it from the
// exported handleInterrupt function of the SoC. It does not return for an
// exception.
func HandleTrap[C InterruptController](intc C) {
	mcause := riscv.MCAUSE.Get()
	num := intc.Number(mcause)
	if mcause&(1<<31) == 0 || num == 0 {
		handleException(mcause)
	}

	// A nested interrupt changes these registers.
	mstatus := riscv.MSTATUS.Get()
	mepc := riscv.MEPC.Get()

	prev := cpuLoadEnterISR()
	priority := intc.Mask(num)
	riscv.Fence()
	intc.Clear(num)

	riscv.MSTATUS.SetBits(riscv.MSTATUS_MIE)
	intc.Handle(num)
	riscv.MSTATUS.ClearBits(riscv.MSTATUS_MIE)

	intc.Unmask(num, priority)
	riscv.Fence()
	cpuLoadSwitch(prev)

	riscv.MCAUSE.Set(intc.ReturnCause(mcause))
	riscv.MSTATUS.Set(mstatus)
	riscv.MEPC.Set(mepc)
}

//go:extern tinygo_saved_ra
var tinygo_saved_ra uintptr

func handleException(mcause uintptr) {
	println("*** Exception:     pc:", riscv.MEPC.Get())
	println("*** Exception:   code:", uint32(mcause&0x1f))
	println("*** Exception: mcause:", mcause)
	println("*** Exception:     ra:", tinygo_saved_ra)
	switch uint32(mcause & 0x1f) {
	case riscv.InstructionAccessFault:
		println("***    virtual address:", riscv.MTVAL.Get())
	case riscv.IllegalInstruction:
		println("***            opcode:", riscv.MTVAL.Get())
	case riscv.LoadAccessFault:
		println("***      read address:", riscv.MTVAL.Get())
	case riscv.StoreOrAMOAccessFault:
		println("***     write address:", riscv.MTVAL.Get())
	}
	for {
		riscv.Asm("wfi")
	}
}
