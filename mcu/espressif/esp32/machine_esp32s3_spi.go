//go:build soc.esp32s3

package esp32

// ESP32-S3 SPI support based on ESP-IDF HAL
// Simple but correct implementation following spi_ll.h
// SPI0 = hardware SPI2 (FSPI), SPI1 = hardware SPI3 (HSPI)
// https://docs.espressif.com/projects/esp-idf/en/latest/esp32s3/api-reference/peripherals/spi_master.html

import (
	"errors"
	"sync"

	"go.helvionics.tech/soc/hal"
	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

const (
	// APB_CLK, MST_CLK_SEL 1. See ESP-IDF hal/esp32s3/include/hal/spi_ll.h spi_ll_master_cal_clock.
	spiClockFreq = 80_000_000

	// Default SPI frequency - maximum safe speed
	SPI_DEFAULT_FREQUENCY = 80_000_000 // 80MHz
)

// ESP32-S3 GPIO Matrix signal indices for SPI - CORRECTED from ESP-IDF gpio_sig_map.h
const (
	// SPI2 (FSPI) signals - Hardware SPI2 - CORRECT VALUES from ESP-IDF
	SPI2_CLK_OUT_IDX = uint32(101) // FSPICLK_OUT_IDX
	SPI2_CLK_IN_IDX  = uint32(101) // FSPICLK_IN_IDX
	SPI2_Q_OUT_IDX   = uint32(102) // FSPIQ_OUT_IDX (MISO)
	SPI2_Q_IN_IDX    = uint32(102) // FSPIQ_IN_IDX
	SPI2_D_OUT_IDX   = uint32(103) // FSPID_OUT_IDX (MOSI)
	SPI2_D_IN_IDX    = uint32(103) // FSPID_IN_IDX
	SPI2_CS0_OUT_IDX = uint32(110) // FSPICS0_OUT_IDX

	// SPI3 (HSPI) signals - Hardware SPI3 - CORRECTED from ESP-IDF gpio_sig_map.h
	// Source: /esp-idf/components/soc/esp32s3/include/soc/gpio_sig_map.h
	SPI3_CLK_OUT_IDX = uint32(66) // Line 136: SPI3_CLK_OUT_IDX
	SPI3_CLK_IN_IDX  = uint32(66) // Line 135: SPI3_CLK_IN_IDX
	SPI3_Q_OUT_IDX   = uint32(67) // Line 138: SPI3_Q_OUT_IDX (MISO)
	SPI3_Q_IN_IDX    = uint32(67) // Line 137: SPI3_Q_IN_IDX
	SPI3_D_OUT_IDX   = uint32(68) // Line 140: SPI3_D_OUT_IDX (MOSI)
	SPI3_D_IN_IDX    = uint32(68) // Line 139: SPI3_D_IN_IDX
	SPI3_CS0_OUT_IDX = uint32(71) // Line 146: SPI3_CS0_OUT_IDX
)

type SPI struct {
	Bus          interface{}
	busID        uint8
	mu           sync.Mutex
	freq         uint32
	mode         uint8
	lsbFirst     bool
	dmaThreshold int
}

var _ hal.SPI = (*SPI)(nil)

// SPIDevice implements hal.SPIDevice (and hal.SPI) for one peripheral sharing
// an *SPI bus.
type SPIDevice struct {
	bus      *SPI
	cs       Pin
	freq     uint32
	mode     uint8
	lsbFirst bool
}

var _ hal.SPIDevice = (*SPIDevice)(nil)

// NewDevice creates a serialized device handle sharing this SPI bus. If cfg.CS
// is not NoPin, it is configured as an output and initialized high (deasserted).
func (spi *SPI) NewDevice(cfg SPIDeviceConfig) *SPIDevice {
	if cfg.CS != NoPin {
		cfg.CS.Configure(PinConfig{Mode: PinOutput})
		cfg.CS.High()
	}
	return &SPIDevice{
		bus:      spi,
		cs:       cfg.CS,
		freq:     cfg.Frequency,
		mode:     cfg.Mode & 3,
		lsbFirst: cfg.LSBFirst,
	}
}

// Begin acquires the bus mutex, applies this device's mode/frequency/bit-order
// if different from the current bus state, asserts CS (if GPIO-driven), and
// returns the raw hal.SPI bus for one or more Tx calls.
func (d *SPIDevice) Begin() hal.SPI {
	d.bus.mu.Lock()
	d.bus.applyDevice(d)
	if d.cs != NoPin {
		d.cs.Low()
	}
	return d.bus
}

// End deasserts CS (if GPIO-driven) and releases the bus mutex acquired by Begin.
func (d *SPIDevice) End() {
	if d.cs != NoPin {
		d.cs.High()
	}
	d.bus.mu.Unlock()
}

// Tx performs one CS-framed SPI transaction implementing hal.SPI.
func (d *SPIDevice) Tx(w, r []byte) error {
	bus := d.Begin()
	err := bus.Tx(w, r)
	d.End()
	return err
}

func (spi *SPI) applyDevice(d *SPIDevice) {
	bus, ok := spi.Bus.(*esp.SPI2_Type)
	if !ok {
		return
	}
	changed := false
	if d.mode != spi.mode {
		m := spiModeFor(d.mode)
		if m&spiModeValid != 0 {
			bus.SetMISC_CK_IDLE_EDGE(m.idleEdge())
			bus.SetUSER_CK_OUT_EDGE(m.outEdge())
			bus.SetUSER_CS_SETUP(m.csSetup())
			spi.mode = d.mode
			changed = true
		}
	}
	if d.freq != 0 && d.freq != spi.freq {
		// A frequency below the minimum leaves the bus clock unchanged.
		if div, ok := freqToClockDiv(d.freq); ok {
			bus.CLOCK.Set(div)
			spi.freq = d.freq
			changed = true
		}
	}
	if d.lsbFirst != spi.lsbFirst {
		bit := uint32(0)
		if d.lsbFirst {
			bit = 1
		}
		bus.SetCTRL_WR_BIT_ORDER(bit)
		bus.SetCTRL_RD_BIT_ORDER(bit)
		spi.lsbFirst = d.lsbFirst
		changed = true
	}
	if changed {
		bus.SetCMD_UPDATE(1)
		for bus.GetCMD_UPDATE() != 0 {
		}
	}
}

// Configure and make the SPI peripheral ready to use.
// Implementation following ESP-IDF HAL with GPIO Matrix routing
func (spi *SPI) Configure(config SPIConfig) error {
	if spi.busID == 0 {
		switch spi.Bus {
		case esp.SPI2:
			spi.busID = 2
		case esp.SPI3:
			spi.busID = 3
		}
	}

	// Set default
	if config.Frequency == 0 {
		config.Frequency = SPI_DEFAULT_FREQUENCY
	}
	if _, ok := freqToClockDiv(config.Frequency); !ok {
		return errSPIFrequencyTooLow
	}

	// Default CS to NoPin so that an unset CS field (zero value = GPIO0)
	// does not accidentally configure GPIO0 as the chip select output.
	if config.CS == 0 {
		config.CS = NoPin
	}

	// Get GPIO Matrix signal indices for this SPI bus
	var sckOutIdx, mosiOutIdx, misoInIdx, csOutIdx uint32
	switch spi.busID {
	case 2: // SPI2 (FSPI)
		sckOutIdx = SPI2_CLK_OUT_IDX
		mosiOutIdx = SPI2_D_OUT_IDX
		misoInIdx = SPI2_Q_IN_IDX
		csOutIdx = SPI2_CS0_OUT_IDX
	case 3: // SPI3 (HSPI)
		sckOutIdx = SPI3_CLK_OUT_IDX
		mosiOutIdx = SPI3_D_OUT_IDX
		misoInIdx = SPI3_Q_IN_IDX
		csOutIdx = SPI3_CS0_OUT_IDX
	default:
		return ErrInvalidSPIBus
	}

	// Route every pin through the GPIO matrix, which works for any pin.
	if config.SDI != NoPin {
		config.SDI.Configure(PinConfig{Mode: PinInput})
		inFunc(misoInIdx).Set(esp.GPIO_FUNC_IN_SEL_CFG_SEL | uint32(config.SDI))
	}

	// Configure SDO (MOSI) pin
	if config.SDO != NoPin {
		config.SDO.Configure(PinConfig{Mode: PinOutput})
		config.SDO.outFunc().Set(mosiOutIdx)
	}

	// Configure SCK (Clock) pin
	if config.SCK != NoPin {
		config.SCK.Configure(PinConfig{Mode: PinOutput})
		config.SCK.outFunc().Set(sckOutIdx)
	}

	// Configure CS (Chip Select) pin
	if config.CS != NoPin {
		config.CS.Configure(PinConfig{Mode: PinOutput})
		config.CS.outFunc().Set(csOutIdx)
	}

	// Enable peripheral clock and reset
	// Without bootloader, we need to be more explicit about clock initialization
	switch spi.busID {
	case 2: // Hardware SPI2 (FSPI)
		esp.SYSTEM.SetPERIP_CLK_EN0_SPI2_CLK_EN(1)
		esp.SYSTEM.SetPERIP_RST_EN0_SPI2_RST(1)
		esp.SYSTEM.SetPERIP_RST_EN0_SPI2_RST(0)
	case 3: // Hardware SPI3 (HSPI)
		esp.SYSTEM.SetPERIP_CLK_EN0_SPI3_CLK_EN(1)
		esp.SYSTEM.SetPERIP_RST_EN0_SPI3_RST(1)
		esp.SYSTEM.SetPERIP_RST_EN0_SPI3_RST(0)
	}

	// Get bus handle - both SPI2 and SPI3 use SPI2_Type
	bus, ok := spi.Bus.(*esp.SPI2_Type)
	if !ok {
		return ErrInvalidSPIBus
	}

	// Reset timing: cs_setup_time = 0, cs_hold_time = 0
	bus.USER1.Set(0)

	// Use all 64 bytes of the buffer
	bus.SetUSER_USR_MISO_HIGHPART(0)
	bus.SetUSER_USR_MOSI_HIGHPART(0)

	// Disable unneeded interrupts and clear all USER bits first
	bus.SLAVE.Set(0)
	bus.USER.Set(0)

	// Clear other important registers like ESP32-C3
	bus.MISC.Set(0)
	bus.CTRL.Set(0)
	bus.CLOCK.Set(0)

	// Clear data buffers like ESP32-C3
	bus.W[0].Set(0)
	bus.W[1].Set(0)
	bus.W[2].Set(0)
	bus.W[3].Set(0)

	// Configure master clock gate - CRITICAL: need CLK_EN bit!
	bus.SetCLK_GATE_CLK_EN(1)         // Enable basic SPI clock (bit 0)
	bus.SetCLK_GATE_MST_CLK_ACTIVE(1) // Enable master clock (bit 1)
	bus.SetCLK_GATE_MST_CLK_SEL(1)    // Select master clock (bit 2)

	// Configure DMA following ESP-IDF HAL
	// Reset DMA configuration
	bus.DMA_CONF.Set(0)
	// Set DMA segment transaction clear enable bits
	bus.SetDMA_CONF_SLV_TX_SEG_TRANS_CLR_EN(1)
	bus.SetDMA_CONF_SLV_RX_SEG_TRANS_CLR_EN(1)
	// dma_seg_trans_en = 0 (already 0 from DMA_CONF.Set(0))

	// Configure master mode
	bus.SetUSER_USR_MOSI(1)     // Enable MOSI
	bus.SetUSER_USR_MISO(1)     // Enable MISO
	bus.SetUSER_DOUTDIN(1)      // Full-duplex mode
	bus.SetCTRL_WR_BIT_ORDER(0) // MSB first
	bus.SetCTRL_RD_BIT_ORDER(0) // MSB first

	// CRITICAL: Enable clock output (from working test)
	bus.SetMISC_CK_DIS(0) // Enable CLK output - THIS IS KEY!

	// Configure SPI mode (CPOL/CPHA) following ESP-IDF HAL
	switch config.Mode {
	case Mode0:
		// CPOL=0, CPHA=0 (default)
	case Mode1:
		bus.SetUSER_CK_OUT_EDGE(1) // CPHA=1
	case Mode2:
		bus.SetMISC_CK_IDLE_EDGE(1) // CPOL=1
		bus.SetUSER_CK_OUT_EDGE(1)  // CPHA=1
	case Mode3:
		bus.SetMISC_CK_IDLE_EDGE(1) // CPOL=1
	}

	// Hold CS for one SPI clock after the last edge, as ESP-IDF spi_bus_add_device
	// does by default. A hold time of 0 adds no delay. See spi_ll_master_set_cs_hold.
	bus.SetUSER_CS_HOLD(1)
	bus.SetUSER1_CS_HOLD_TIME(1)

	// Configure SPI bus clock
	div, _ := freqToClockDiv(config.Frequency)
	bus.CLOCK.Set(div)

	if config.LSBFirst {
		bus.SetCTRL_WR_BIT_ORDER(1)
		bus.SetCTRL_RD_BIT_ORDER(1)
	}
	spi.freq = config.Frequency
	spi.mode = config.Mode & 3
	spi.lsbFirst = config.LSBFirst
	if config.DMAThreshold == 0 {
		spi.dmaThreshold = spiS3DefaultDMAThreshold
	} else {
		spi.dmaThreshold = config.DMAThreshold
	}

	// Sync config registers so CK_IDLE_EDGE takes effect before CS asserts (ESP32-S3 TRM section 29.4).
	bus.SetCMD_UPDATE(1)
	for bus.GetCMD_UPDATE() != 0 {
	}

	return nil
}

// Transfer writes/reads a single byte using the SPI interface.
// Implementation following ESP-IDF HAL spi_ll_user_start with proper USER register setup
func (spi *SPI) Transfer(w byte) (byte, error) {
	// Both SPI2 and SPI3 use SPI2_Type
	bus, ok := spi.Bus.(*esp.SPI2_Type)
	if !ok {
		return 0, errors.New("invalid SPI bus type")
	}

	// Set transfer length (8 bits = 7 in register)
	bus.SetMS_DLEN_MS_DATA_BITLEN(7)

	// Clear any pending interrupt flags BEFORE starting transaction
	bus.SetDMA_INT_CLR_TRANS_DONE(1)

	// Write data to buffer (use W0 register)
	bus.W[0].Set(uint32(w))

	// CRITICAL: Apply configuration before transmission (like ESP-IDF spi_ll_apply_config)
	bus.SetCMD_UPDATE(1)
	for bus.GetCMD_UPDATE() != 0 {
		// Wait for config to be applied
	}

	// Start transaction following ESP-IDF HAL spi_ll_user_start
	bus.SetCMD_USR(1)

	// Wait for completion using CMD_USR flag (like ESP32-C3 approach)
	// Hardware clears CMD_USR when transaction is complete
	timeout := 100000
	for bus.GetCMD_USR() != 0 && timeout > 0 {
		timeout--
		// Wait for CMD_USR to be cleared by hardware
	}

	if timeout == 0 {
		return 0, errors.New("SPI transfer timeout")
	}

	// Read received data from W0 register
	result := byte(bus.W[0].Get() & 0xFF)
	return result, nil
}

// Tx handles read/write operation for SPI interface. Since SPI is a synchronous write/read
// interface, there must always be the same number of bytes written as bytes read.
// This is accomplished by sending zero bits if r is bigger than w or discarding
// the incoming data if w is bigger than r.
// Optimized implementation ported from ESP32-C3 for better performance.
func (spi *SPI) Tx(w, r []byte) error {
	if handled, err := spi.tryDMATx(w, r); handled {
		return err
	}
	toTransfer := len(w)
	if len(r) > toTransfer {
		toTransfer = len(r)
	}

	// Get bus handle - both SPI2 and SPI3 use SPI2_Type
	bus, ok := spi.Bus.(*esp.SPI2_Type)
	if !ok {
		return ErrInvalidSPIBus
	}

	for toTransfer > 0 {
		// Chunk 64 bytes at a time.
		chunkSize := toTransfer
		if chunkSize > 64 {
			chunkSize = 64
		}

		// Fill tx buffer.
		spiTxFillBuffer(&bus.W, w)

		// Do the transfer.
		bus.SetMS_DLEN_MS_DATA_BITLEN(uint32(chunkSize)*8 - 1)

		bus.SetCMD_UPDATE(1)
		for bus.GetCMD_UPDATE() != 0 {
		}

		bus.SetCMD_USR(1)
		for bus.GetCMD_USR() != 0 {
		}

		// Read rx buffer.
		rxSize := chunkSize
		if rxSize > len(r) {
			rxSize = len(r)
		}
		for i := 0; i < rxSize; i++ {
			r[i] = byte(bus.W[i/4].Get() >> ((i % 4) * 8))
		}

		// Cut off some part of the output buffer so the next iteration we will
		// only send the remaining bytes.
		if len(w) < chunkSize {
			w = nil
		} else {
			w = w[chunkSize:]
		}
		if len(r) < chunkSize {
			r = nil
		} else {
			r = r[chunkSize:]
		}
		toTransfer -= chunkSize
	}

	return nil
}
