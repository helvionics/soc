//go:build soc.avr && (soc.atmega || atmega32u4)

package avr

import (
	avr "go.helvionics.tech/soc/mcu/microchip/avr/reg"
	"runtime/volatile"
	"unsafe"
)

// SPIConfig is used to store config info for SPI.
type SPIConfig struct {
	Frequency uint32
	LSBFirst  bool
	Mode      uint8
}

// SPI is for the Serial Peripheral Interface
// Data is taken from http://ww1.microchip.com/downloads/en/DeviceDoc/ATmega48A-PA-88A-PA-168A-PA-328-P-DS-DS40002061A.pdf page 169 and following
type SPI struct {
	// The registers for the SPIx port set by the chip
	spcr *volatile.Register8
	spdr *volatile.Register8
	spsr *volatile.Register8

	spcrR0   byte
	spcrR1   byte
	spcrCPHA byte
	spcrCPOL byte
	spcrDORD byte
	spcrSPE  byte
	spcrMSTR byte

	spsrI2X  byte
	spsrSPIF byte

	// The io pins for the SPIx port set by the chip
	sck Pin
	sdi Pin
	sdo Pin
	cs  Pin
}

// NewSPI0 returns a statically-initialized SPI0 peripheral for ATmega.
func NewSPI0() *SPI {
	return &SPI{
		spcr:     avr.SPCR,
		spdr:     avr.SPDR,
		spsr:     avr.SPSR,
		spcrR0:   avr.SPCR_SPR0,
		spcrR1:   avr.SPCR_SPR1,
		spcrCPHA: avr.SPCR_CPHA,
		spcrCPOL: avr.SPCR_CPOL,
		spcrDORD: avr.SPCR_DORD,
		spcrSPE:  avr.SPCR_SPE,
		spcrMSTR: avr.SPCR_MSTR,
		spsrI2X:  avr.SPSR_SPI2X,
		spsrSPIF: avr.SPSR_SPIF,
		sck:      spi0SCK,
		sdo:      spi0SDO,
		sdi:      spi0SDI,
		cs:       spi0CS,
	}
}

// Configure is intended to setup the SPI interface.
func (s *SPI) Configure(config SPIConfig) error {
	if s.spcr == nil {
		s.spcr = avr.SPCR
		s.spdr = avr.SPDR
		s.spsr = avr.SPSR
		s.spcrR0 = avr.SPCR_SPR0
		s.spcrR1 = avr.SPCR_SPR1
		s.spcrCPHA = avr.SPCR_CPHA
		s.spcrCPOL = avr.SPCR_CPOL
		s.spcrDORD = avr.SPCR_DORD
		s.spcrSPE = avr.SPCR_SPE
		s.spcrMSTR = avr.SPCR_MSTR
		s.spsrI2X = avr.SPSR_SPI2X
		s.spsrSPIF = avr.SPSR_SPIF
		s.sck = spi0SCK
		s.sdo = spi0SDO
		s.sdi = spi0SDI
		s.cs = spi0CS
	}

	// This is only here to help catch a bug with the configuration
	// where a machine missed a value.
	if s.spcr == (*volatile.Register8)(unsafe.Pointer(uintptr(0))) ||
		s.spsr == (*volatile.Register8)(unsafe.Pointer(uintptr(0))) ||
		s.spdr == (*volatile.Register8)(unsafe.Pointer(uintptr(0))) ||
		s.sck == 0 || s.sdi == 0 || s.sdo == 0 {
		return errSPIInvalidMachineConfig
	}

	// Make the defaults meaningful
	if config.Frequency == 0 {
		config.Frequency = 4000000
	}

	// Default all port configuration bits to 0 for simplicity
	s.spcr.Set(0)
	s.spsr.Set(0)

	// Setup pins output configuration
	s.sck.Configure(PinConfig{Mode: PinOutput})
	s.sdi.Configure(PinConfig{Mode: PinInput})
	s.sdo.Configure(PinConfig{Mode: PinOutput})

	// Prevent CS glitches if the pin is enabled Low (0, default)
	s.cs.High()
	// If the CS pin is not configured as output the SPI port operates in
	// slave mode.
	s.cs.Configure(PinConfig{Mode: PinOutput})

	frequencyDivider := CPUFrequency() / config.Frequency

	switch {
	case frequencyDivider >= 128:
		s.spcr.SetBits(s.spcrR0 | s.spcrR1)
	case frequencyDivider >= 64:
		s.spcr.SetBits(s.spcrR1)
	case frequencyDivider >= 32:
		s.spcr.SetBits(s.spcrR1)
		s.spsr.SetBits(s.spsrI2X)
	case frequencyDivider >= 16:
		s.spcr.SetBits(s.spcrR0)
	case frequencyDivider >= 8:
		s.spcr.SetBits(s.spcrR0)
		s.spsr.SetBits(s.spsrI2X)
	case frequencyDivider >= 4:
		// The clock is already set to all 0's.
	default: // defaults to fastest which is /2
		s.spsr.SetBits(s.spsrI2X)
	}

	switch config.Mode {
	case Mode1:
		s.spcr.SetBits(s.spcrCPHA)
	case Mode2:
		s.spcr.SetBits(s.spcrCPOL)
	case Mode3:
		s.spcr.SetBits(s.spcrCPHA | s.spcrCPOL)
	default: // default is mode 0
	}

	if config.LSBFirst {
		s.spcr.SetBits(s.spcrDORD)
	}

	// enable SPI, set controller, set clock rate
	s.spcr.SetBits(s.spcrSPE | s.spcrMSTR)

	return nil
}

// Transfer writes the byte into the register and returns the read content
func (s *SPI) Transfer(b byte) (byte, error) {
	s.spdr.Set(uint8(b))

	for !s.spsr.HasBits(s.spsrSPIF) {
	}

	return byte(s.spdr.Get()), nil
}
