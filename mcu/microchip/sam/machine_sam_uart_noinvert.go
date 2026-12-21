//go:build soc.sam && !soc.atsamd51 && !soc.atsame5x

package sam

// Hardware inversion is not supported on SAMD21.
func (uart *UART) setInversion(config UARTConfig) {
}
