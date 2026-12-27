//go:build soc.esp32c3 || soc.esp32c5 || soc.esp32c6

package esp32

func (spi *SPI) tryDMATx(w, r []byte) (bool, error) {
	return false, nil
}
