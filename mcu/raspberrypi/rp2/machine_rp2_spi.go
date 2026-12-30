//go:build soc.rp2040 || soc.rp2350

package rp2

import (
	"errors"
	"sync"
	"unsafe"

	"go.helvionics.tech/soc/hal"
	rp "go.helvionics.tech/soc/mcu/raspberrypi/rp2/reg"
)

// SPIConfig is used to store config info for SPI.
type SPIConfig struct {
	Frequency uint32
	// LSB not supported on rp2040.
	LSBFirst bool
	// Mode's two most LSB are CPOL and CPHA. i.e. Mode==2 (0b10) is CPOL=1, CPHA=0
	Mode uint8
	// Serial clock pin
	SCK Pin
	// TX or Serial Data Out (MOSI if rp2040 is master)
	SDO Pin
	// RX or Serial Data In (MISO if rp2040 is master)
	SDI Pin
	// DMAThreshold is the minimum byte count to use dual-channel DMA for rx/txrx
	// (0 uses default 32 bytes; negative disables DMA for rx/txrx).
	DMAThreshold int
}

// SPIDeviceConfig configures one peripheral sharing an *SPI bus.
type SPIDeviceConfig struct {
	CS        Pin    // Optional active-low GPIO CS; NoPin if hardware-managed.
	Frequency uint32 // Hz (0 inherits the bus frequency).
	Mode      uint8  // SPI mode 0..3.
}

const spiDefaultDMAThreshold = 32

var (
	ErrLSBNotSupported = errors.New("SPI LSB unsupported on PL022")
	ErrSPITimeout      = errors.New("SPI timeout")
	ErrSPIBaud         = errors.New("SPI baud too low or above 66.5Mhz")
	ErrSPIDMA          = errors.New("SPI DMA bus error")
	errSPIInvalidSDI   = errors.New("invalid SPI SDI pin")
	errSPIInvalidSDO   = errors.New("invalid SPI SDO pin")
	errSPIInvalidSCK   = errors.New("invalid SPI SCK pin")
)

const dmaErrorBits = rp.DMA_CH0_CTRL_TRIG_AHB_ERROR |
	rp.DMA_CH0_CTRL_TRIG_READ_ERROR |
	rp.DMA_CH0_CTRL_TRIG_WRITE_ERROR

type SPI struct {
	Bus          *rp.SPI0_Type
	mu           sync.Mutex
	freq         uint32
	mode         uint8
	dmaThreshold int
}

// SPIDevice implements hal.SPIDevice (and hal.SPI) for one peripheral sharing
// an *SPI bus.
type SPIDevice struct {
	bus  *SPI
	cs   Pin
	freq uint32
	mode uint8
}

// NewDevice creates a serialized device handle sharing this SPI bus. If cfg.CS
// is not NoPin, it is configured as an output and initialized high (deasserted).
func (spi *SPI) NewDevice(cfg SPIDeviceConfig) *SPIDevice {
	if cfg.CS != NoPin {
		cfg.CS.Configure(PinConfig{Mode: PinOutput})
		cfg.CS.High()
	}
	return &SPIDevice{
		bus:  spi,
		cs:   cfg.CS,
		freq: cfg.Frequency,
		mode: cfg.Mode & 3,
	}
}

// Begin acquires the bus mutex, applies this device's mode and frequency if
// different from the current bus state, asserts CS (if GPIO-driven), and
// returns the raw hal.SPI bus for one or more Tx calls.
func (d *SPIDevice) Begin() hal.SPI {
	d.bus.mu.Lock()
	if d.mode != d.bus.mode {
		d.bus.setFormat(d.mode)
		d.bus.mode = d.mode
	}
	if d.freq != 0 && d.freq != d.bus.freq {
		_ = d.bus.SetBaudRate(d.freq)
	}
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

// Tx handles read/write operation for SPI interface. Since SPI is a synchronous write/read
// interface, there must always be the same number of bytes written as bytes read.
// The Tx method knows about this, and offers a few different ways of calling it.
//
// This form sends the bytes in tx buffer, putting the resulting bytes read into the rx buffer.
// Note that the tx and rx buffers must be the same size:
//
//	spi.Tx(tx, rx)
//
// This form sends the tx buffer, ignoring the result. Useful for sending "commands" that return zeros
// until all the bytes in the command packet have been received:
//
//	spi.Tx(tx, nil)
//
// This form sends zeros, putting the result into the rx buffer. Good for reading a "result packet":
//
//	spi.Tx(nil, rx)
//
// Remark: This implementation (RP2040) allows reading into buffer with a custom repeated
// value on tx.
//
//	spi.Tx([]byte{0xff}, rx) // may cause unwanted heap allocations.
//
// This form sends 0xff and puts the result into rx buffer. Useful for reading from SD cards
// which require 0xff input on SI.
func (spi *SPI) Tx(w, r []byte) (err error) {
	switch {
	case w == nil:
		// read only, so write zero and read a result.
		err = spi.rx(r, 0)
	case r == nil:
		// write only
		err = spi.tx(w)
	case len(w) == 1 && len(r) > 1:
		// Read with custom repeated value.
		err = spi.rx(r, w[0])
	default:
		// write/read
		err = spi.txrx(w, r)
	}
	return err
}

// Write a single byte and read a single byte from TX/RX FIFO.
func (spi *SPI) Transfer(w byte) (byte, error) {
	for !spi.isWritable() {
	}

	spi.Bus.SSPDR.Set(uint32(w))

	for !spi.isReadable() {
	}
	return uint8(spi.Bus.SSPDR.Get()), nil
}

func (spi *SPI) SetBaudRate(br uint32) error {
	const maxBaud uint32 = 66.5 * MHz // max output frequency is 66.5MHz on rp2040. see Note page 527.
	// Find smallest prescale value which puts output frequency in range of
	// post-divide. Prescale is an even number from 2 to 254 inclusive.
	var prescale, postdiv uint32
	freq := CPUFrequency()
	for prescale = 2; prescale < 255; prescale += 2 {
		if uint64(freq) <= uint64(prescale*256)*uint64(br) {
			break
		}
	}
	if prescale > 254 || br > maxBaud {
		return ErrSPIBaud
	}
	// Find largest post-divide which makes output <= baudrate. Post-divide is
	// an integer in the range 1 to 256 inclusive.
	for postdiv = 256; postdiv > 1; postdiv-- {
		if freq/(prescale*(postdiv-1)) > br {
			break
		}
	}
	spi.Bus.SSPCPSR.Set(prescale)
	spi.Bus.SSPCR0.ReplaceBits((postdiv-1)<<rp.SPI0_SSPCR0_SCR_Pos, rp.SPI0_SSPCR0_SCR_Msk, 0)
	spi.freq = br
	return nil
}

func (spi *SPI) GetBaudRate() uint32 {
	freqin := CPUFrequency()
	prescale := spi.Bus.SSPCPSR.Get()
	postdiv := ((spi.Bus.SSPCR0.Get() & rp.SPI0_SSPCR0_SCR_Msk) >> rp.SPI0_SSPCR0_SCR_Pos) + 1
	return freqin / (prescale * postdiv)
}

// Configure is intended to setup/initialize the SPI interface.
// Default baudrate of 4MHz is used if Frequency == 0. Default
// word length (data bits) is 8.
// Below is a list of GPIO pins corresponding to SPI0 bus on the rp2040:
//
//	SI : 0, 4, 17  a.k.a RX and MISO (if rp2040 is master)
//	SO : 3, 7, 19  a.k.a TX and MOSI (if rp2040 is master)
//	SCK: 2, 6, 18
//
// SPI1 bus GPIO pins:
//
//	SI : 8, 12
//	SO : 11, 15
//	SCK: 10, 14
//
// No pin configuration is needed of SCK, SDO and SDI needed after calling Configure.
func (spi *SPI) Configure(config SPIConfig) error {
	const defaultBaud uint32 = 4 * MHz
	if err := spi.validPins(config); err != nil {
		return err
	}
	if config.Frequency == 0 {
		config.Frequency = defaultBaud
	}
	// SPI pin configuration
	rp.GPIOSetFunction(uint8(config.SCK), fnSPI)
	rp.GPIOSetFunction(uint8(config.SDO), fnSPI)
	if config.SDI != NoPin {
		rp.GPIOSetFunction(uint8(config.SDI), fnSPI)
	}

	return spi.initSPI(config)
}

func (spi *SPI) initSPI(config SPIConfig) (err error) {
	spi.reset()
	// LSB-first not supported on PL022:
	if config.LSBFirst {
		return ErrLSBNotSupported
	}
	err = spi.SetBaudRate(config.Frequency)
	// Set SPI Format (CPHA and CPOL) and frame format (default is Motorola)
	spi.mode = config.Mode & 3
	spi.setFormat(spi.mode)
	if config.DMAThreshold == 0 {
		spi.dmaThreshold = spiDefaultDMAThreshold
	} else {
		spi.dmaThreshold = config.DMAThreshold
	}

	// Always enable DREQ signals -- harmless if DMA is not listening
	spi.Bus.SSPDMACR.SetBits(rp.SPI0_SSPDMACR_TXDMAE | rp.SPI0_SSPDMACR_RXDMAE)
	// Finally enable the SPI
	spi.Bus.SSPCR1.SetBits(rp.SPI0_SSPCR1_SSE)
	return err
}

func (spi *SPI) setFormat(mode uint8) {
	cpha := uint32(mode) & 1
	cpol := uint32(mode>>1) & 1
	spi.Bus.SSPCR0.ReplaceBits(
		(cpha<<rp.SPI0_SSPCR0_SPH_Pos)|
			(cpol<<rp.SPI0_SSPCR0_SPO_Pos)|
			(uint32(7)<<rp.SPI0_SSPCR0_DSS_Pos), // Set databits (SPI word length) to 8 bits.
		rp.SPI0_SSPCR0_SPH_Msk|rp.SPI0_SSPCR0_SPO_Msk|rp.SPI0_SSPCR0_DSS_Msk|rp.SPI0_SSPCR0_FRF_Msk, 0)
}

// reset resets SPI and waits until reset is done.
func (spi *SPI) reset() {
	resetVal := spi.deinit()
	unresetBlockWait(resetVal)
}

func (spi *SPI) deinit() (resetVal uint32) {
	switch spi.Bus {
	case rp.SPI0:
		resetVal = rp.RESETS_RESET_SPI0
	case rp.SPI1:
		resetVal = rp.RESETS_RESET_SPI1
	}
	// Perform SPI reset.
	resetBlock(resetVal)
	return resetVal
}

// isWritable returns false if no space is available to write. True if a write is possible
func (spi *SPI) isWritable() bool {
	return spi.Bus.SSPSR.HasBits(rp.SPI0_SSPSR_TNF)
}

// isReadable returns true if a read is possible i.e. data is present
func (spi *SPI) isReadable() bool {
	return spi.Bus.SSPSR.HasBits(rp.SPI0_SSPSR_RNE)
}

// PrintRegs prints SPI's peripheral common registries current values
func (spi *SPI) PrintRegs() {
	cr0 := spi.Bus.SSPCR0.Get()
	cr1 := spi.Bus.SSPCR1.Get()
	dmacr := spi.Bus.SSPDMACR.Get()
	cpsr := spi.Bus.SSPCPSR.Get()
	dr := spi.Bus.SSPDR.Get()
	ris := spi.Bus.SSPRIS.Get()
	println("CR0:", cr0)
	println("CR1:", cr1)
	println("DMACR:", dmacr)
	println("CPSR:", cpsr)
	println("DR:", dr)
	println("RIS:", ris)
}

func (spi *SPI) isBusy() bool {
	return spi.Bus.SSPSR.HasBits(rp.SPI0_SSPSR_BSY)
}

// tx writes buffer to SPI ignoring Rx.
func (spi *SPI) tx(tx []byte) error {
	if len(tx) == 0 {
		// We don't have to do anything.
		// This avoids a panic in &tx[0] when len(tx) == 0.
		return nil
	}

	// Pick the DMA channel reserved for this SPI peripheral.
	channel, dreq := spi.txDMAChannel()
	ch := &dmaChannels[channel]

	prepareDMAChannel(channel)

	// Configure the DMA peripheral as follows:
	//   - set read address, write address, and number of transfer units (bytes)
	//   - increment read address (in memory), don't increment write address (SSPDR)
	//   - set data size to single bytes
	//   - set the DREQ so that the DMA will fill the SPI FIFO as needed
	//   - chain to itself, which disables chaining
	//   - start the transfer
	ch.READ_ADDR.Set(uint32(unsafeNoEscape(unsafe.Pointer(unsafe.SliceData(tx)))))
	ch.WRITE_ADDR.Set(uint32(uintptr(unsafe.Pointer(&spi.Bus.SSPDR))))
	ch.TRANS_COUNT.Set(uint32(len(tx)))
	ch.CTRL_TRIG.Set(rp.DMA_CH0_CTRL_TRIG_INCR_READ |
		rp.DMA_CH0_CTRL_TRIG_DATA_SIZE_SIZE_BYTE<<rp.DMA_CH0_CTRL_TRIG_DATA_SIZE_Pos |
		dreq<<rp.DMA_CH0_CTRL_TRIG_TREQ_SEL_Pos |
		channel<<rp.DMA_CH0_CTRL_TRIG_CHAIN_TO_Pos |
		rp.DMA_CH0_CTRL_TRIG_EN)

	dmaErr := waitDMAChannel(ch, channel)

	// Make sure the read buffer stays alive until this point (in the unlikely
	// case the tx slice wasn't read after this function returns and a GC cycle
	// happened in the meantime).
	keepAliveNoEscape(unsafe.Pointer(unsafe.SliceData(tx)))

	// We didn't read any result values, which means the RX FIFO has likely
	// overflown. We have to clean up this mess now.

	// Drain RX FIFO, then wait for shifting to finish (which may be *after*
	// TX FIFO drains), then drain RX FIFO again
	for spi.isReadable() {
		spi.Bus.SSPDR.Get()
	}
	for spi.isBusy() {
		gosched()
	}
	for spi.isReadable() {
		spi.Bus.SSPDR.Get()
	}
	// Don't leave overrun flag set
	spi.Bus.SSPICR.Set(rp.SPI0_SSPICR_RORIC)
	return dmaErr
}

func (spi *SPI) txDMAChannel() (channel, dreq uint32) {
	if spi.Bus == rp.SPI0 {
		return spi0DMAChannel, rp.DREQ_SPI0_TX
	}
	return spi1DMAChannel, rp.DREQ_SPI1_TX
}

func (spi *SPI) rxDMAChannel() (channel, dreq uint32) {
	if spi.Bus == rp.SPI0 {
		return spi0RxDMAChannel, rp.DREQ_SPI0_RX
	}
	return spi1RxDMAChannel, rp.DREQ_SPI1_RX
}

func (spi *SPI) dmaEnabledFor(n int) bool {
	thresh := spi.dmaThreshold
	if thresh == 0 {
		thresh = spiDefaultDMAThreshold
	}
	return thresh > 0 && n >= thresh
}

// dmaTxRx performs a dual-channel DMA transfer using the TX and RX channels
// reserved for this SPI instance. When tx is nil, txRepeat is sent repeatedly.
func (spi *SPI) dmaTxRx(tx []byte, txRepeat byte, rx []byte) error {
	n := len(rx)
	if n == 0 {
		return nil
	}

	// Drain any stale RX FIFO bytes before arming RX DMA.
	for spi.isReadable() {
		spi.Bus.SSPDR.Get()
	}
	spi.Bus.SSPICR.Set(rp.SPI0_SSPICR_RORIC)

	txChIdx, txDREQ := spi.txDMAChannel()
	rxChIdx, rxDREQ := spi.rxDMAChannel()
	txCh := &dmaChannels[txChIdx]
	rxCh := &dmaChannels[rxChIdx]

	prepareDMAChannel(rxChIdx)
	prepareDMAChannel(txChIdx)

	drAddr := uint32(uintptr(unsafe.Pointer(&spi.Bus.SSPDR)))

	// Arm RX DMA first so no received bytes can be missed once TX starts.
	rxCh.READ_ADDR.Set(drAddr)
	rxCh.WRITE_ADDR.Set(uint32(unsafeNoEscape(unsafe.Pointer(unsafe.SliceData(rx)))))
	rxCh.TRANS_COUNT.Set(uint32(n))
	rxCh.CTRL_TRIG.Set(rp.DMA_CH0_CTRL_TRIG_INCR_WRITE |
		rp.DMA_CH0_CTRL_TRIG_DATA_SIZE_SIZE_BYTE<<rp.DMA_CH0_CTRL_TRIG_DATA_SIZE_Pos |
		rxDREQ<<rp.DMA_CH0_CTRL_TRIG_TREQ_SEL_Pos |
		rxChIdx<<rp.DMA_CH0_CTRL_TRIG_CHAIN_TO_Pos |
		rp.DMA_CH0_CTRL_TRIG_EN)

	// Arm TX DMA (incrementing for txrx, constant txRepeat byte for rx-only).
	repeatBuf := txRepeat
	txCtrl := rp.DMA_CH0_CTRL_TRIG_DATA_SIZE_SIZE_BYTE<<rp.DMA_CH0_CTRL_TRIG_DATA_SIZE_Pos |
		txDREQ<<rp.DMA_CH0_CTRL_TRIG_TREQ_SEL_Pos |
		txChIdx<<rp.DMA_CH0_CTRL_TRIG_CHAIN_TO_Pos |
		rp.DMA_CH0_CTRL_TRIG_EN
	if tx != nil {
		txCh.READ_ADDR.Set(uint32(unsafeNoEscape(unsafe.Pointer(unsafe.SliceData(tx)))))
		txCtrl |= rp.DMA_CH0_CTRL_TRIG_INCR_READ
	} else {
		txCh.READ_ADDR.Set(uint32(unsafeNoEscape(unsafe.Pointer(&repeatBuf))))
	}
	txCh.WRITE_ADDR.Set(drAddr)
	txCh.TRANS_COUNT.Set(uint32(n))
	txCh.CTRL_TRIG.Set(txCtrl)

	rxErr := waitDMAChannel(rxCh, rxChIdx)
	var txErr error
	if rxErr != nil {
		abortSPITransfer(txCh, txChIdx)
	} else {
		txErr = waitDMAChannel(txCh, txChIdx)
	}

	if tx != nil {
		keepAliveNoEscape(unsafe.Pointer(unsafe.SliceData(tx)))
	} else {
		keepAliveNoEscape(unsafe.Pointer(&repeatBuf))
	}
	keepAliveNoEscape(unsafe.Pointer(unsafe.SliceData(rx)))

	for spi.isBusy() {
		gosched()
	}
	if rxErr != nil {
		return rxErr
	}
	return txErr
}

func abortSPITransfer(ch *dmaChannel, channel uint32) {
	mask := uint32(1) << channel
	chainTo := channel << rp.DMA_CH0_CTRL_TRIG_CHAIN_TO_Pos

	// Disable chaining before aborting. RP2350-E5 requires this ordering.
	ch.AL1_CTRL.Set(chainTo)
	rp.DMA.CHAN_ABORT.Set(mask)
	for rp.DMA.CHAN_ABORT.Get()&mask != 0 {
	}
	for ch.CTRL_TRIG.Get()&rp.DMA_CH0_CTRL_TRIG_BUSY != 0 {
	}

	ch.AL1_CTRL.Set(dmaErrorBits | chainTo)
	rp.DMA.INTR.Set(mask)
}

// rx reads buffer to SPI ignoring x.
// txrepeat is output repeatedly on SO as data is read in from SI.
// Generally this can be 0, but some devices require a specific value here,
// e.g. SD cards expect 0xff
func (spi *SPI) rx(rx []byte, txrepeat byte) error {
	plen := len(rx)
	if spi.dmaEnabledFor(plen) {
		return spi.dmaTxRx(nil, txrepeat, rx)
	}
	const fifoDepth = 8 // see txrx
	var rxleft, txleft = plen, plen
	bus := spi.Bus
	for txleft != 0 || rxleft != 0 {
		if txleft != 0 && bus.SSPSR.HasBits(rp.SPI0_SSPSR_TNF) && rxleft < txleft+fifoDepth {
			bus.SSPDR.Set(uint32(txrepeat))
			txleft--
		}
		if rxleft != 0 && bus.SSPSR.HasBits(rp.SPI0_SSPSR_RNE) {
			rx[plen-rxleft] = uint8(bus.SSPDR.Get())
			rxleft--
			continue
		}
	}
	for spi.isBusy() {
		gosched()
	}
	return nil
}

// Write len bytes from src to SPI. Simultaneously read len bytes from SPI to dst.
// Note this function is guaranteed to exit in a known amount of time (bits sent * time per bit)
func (spi *SPI) txrx(tx, rx []byte) error {
	plen := len(tx)
	if plen != len(rx) {
		return ErrTxInvalidSliceSize
	}
	if spi.dmaEnabledFor(plen) {
		return spi.dmaTxRx(tx, 0, rx)
	}
	// Never have more transfers in flight than will fit into the RX FIFO,
	// else FIFO will overflow if this code is heavily interrupted.
	const fifoDepth = 8
	var rxleft, txleft = plen, plen
	bus := spi.Bus
	for txleft != 0 || rxleft != 0 {
		if txleft != 0 && bus.SSPSR.HasBits(rp.SPI0_SSPSR_TNF) && rxleft < txleft+fifoDepth {
			bus.SSPDR.Set(uint32(tx[plen-txleft]))
			txleft--
		}
		if rxleft != 0 && bus.SSPSR.HasBits(rp.SPI0_SSPSR_RNE) {
			rx[plen-rxleft] = uint8(bus.SSPDR.Get())
			rxleft--
		}
	}

	if txleft != 0 || rxleft != 0 {
		// Transaction ended early due to timeout
		return ErrSPITimeout
	}
	for spi.isBusy() {
		gosched()
	}
	return nil
}
