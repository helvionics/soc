//go:build soc.esp32p4

package esp32

import (
	"encoding/binary"
	"unsafe"
)

//export esp32p4_spi1_erase_sector
func spi1EraseSector(addr uint32)

//export esp32p4_spi1_write_chunk
func spi1WriteChunk(addr uint32, words *uint32, nbytes uint32)

const (
	flashPageSize  = 256
	flashChunkSize = 64 // SPI1 W0..W15 holds 64 bytes
)

func (f flashBlockDevice) writeAt(p []byte, off int64) (n int, err error) {
	address := writeAddress(off)
	padded := flashPad(p, int(f.WriteBlockSize()))

	state, multicore := flashSafeEnter()
	defer flashSafeExit(state, multicore)

	// Write in chunks of at most 64 bytes without crossing a 256-byte page boundary.
	// Copy each chunk into an SRAM stack buffer so the IRAM routine never touches flash/PSRAM.
	var words [16]uint32
	written := 0
	for written < len(padded) {
		addr := address + uint32(written)
		pageRem := int(flashPageSize - (addr % flashPageSize))
		chunk := min(len(padded)-written, flashChunkSize, pageRem)

		for i := range words {
			words[i] = 0xffffffff
		}
		for i := 0; i < chunk; i += 4 {
			words[i/4] = binary.LittleEndian.Uint32(padded[written+i:])
		}
		spi1WriteChunk(addr, (*uint32)(unsafe.Pointer(&words[0])), uint32(chunk))
		written += chunk
	}

	CacheInvalidate(readAddress(off), uintptr(len(padded)))
	return len(padded), nil
}

func (f flashBlockDevice) eraseBlocks(start, length int64) error {
	address := writeAddress(start * f.EraseBlockSize())

	state, multicore := flashSafeEnter()
	defer flashSafeExit(state, multicore)

	for i := int64(0); i < length; i++ {
		sectorAddr := address + uint32(i*f.EraseBlockSize())
		spi1EraseSector(sectorAddr)
	}

	CacheInvalidate(readAddress(start*f.EraseBlockSize()), uintptr(length*f.EraseBlockSize()))
	return nil
}
