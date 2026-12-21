//go:build soc.atsamd21

package sam

var (
	UART0 = &sercomUSART0
	UART1 = &sercomUSART1
	I2C0  = sercomI2CM3
	SPI0  = sercomSPIM4
)
