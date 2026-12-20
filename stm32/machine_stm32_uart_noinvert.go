//go:build soc.stm32 && (soc.stm32f1 || soc.stm32f4)

package stm32

// Hardware inversion is not supported on F1/F4.
func (uart *UART) setInversion(config UARTConfig) {
}
