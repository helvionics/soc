//go:build soc.mimxrt1062

package imxrt

import (
	"runtime/interrupt"
	"runtime/volatile"

	nxp "go.helvionics.tech/soc/mcu/nxp/imxrt/reg"
)

// MuxSelect describes an IOMUXC daisy-chain input selector.
type MuxSelect struct {
	Mux uint8
	Sel *volatile.Register32
}

// HandleInterrupt dispatches the LPUART IRQ to the driver.
func (uart *UART) HandleInterrupt(intr interrupt.Interrupt) {
	uart.handleInterrupt(intr)
}

// NewUART constructs a board-configured LPUART instance.
// The caller must assign UART.Interrupt using interrupt.New with a constant IRQ.
func NewUART(bus *nxp.LPUART_Type, muxRX, muxTX MuxSelect) *UART {
	return &UART{
		Bus:      bus,
		Buffer:   NewRingBuffer(),
		txBuffer: NewRingBuffer(),
		muxRX:    muxSelect{mux: muxRX.Mux, sel: muxRX.Sel},
		muxTX:    muxSelect{mux: muxTX.Mux, sel: muxTX.Sel},
	}
}

// NewI2C constructs a board-configured LPI2C instance.
func NewI2C(bus *nxp.LPI2C_Type, sda, scl Pin, muxSDA, muxSCL MuxSelect) *I2C {
	return &I2C{
		Bus:    bus,
		sda:    sda,
		scl:    scl,
		muxSDA: muxSelect{mux: muxSDA.Mux, sel: muxSDA.Sel},
		muxSCL: muxSelect{mux: muxSCL.Mux, sel: muxSCL.Sel},
	}
}

// NewSPI constructs a board-configured LPSPI instance.
func NewSPI(bus *nxp.LPSPI_Type, muxSDI, muxSDO, muxSCK, muxCS MuxSelect) *SPI {
	return &SPI{
		Bus:    bus,
		muxSDI: muxSelect{mux: muxSDI.Mux, sel: muxSDI.Sel},
		muxSDO: muxSelect{mux: muxSDO.Mux, sel: muxSDO.Sel},
		muxSCK: muxSelect{mux: muxSCK.Mux, sel: muxSCK.Sel},
		muxCS:  muxSelect{mux: muxCS.Mux, sel: muxCS.Sel},
	}
}
