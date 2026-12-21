//go:build soc.atsamd51

package sam

var (
	UART0 = &sercomUSART5
	UART1 = &sercomUSART5
	UART2 = &sercomUSART0
	I2C0  = sercomI2CM2
	SPI0  = sercomSPIM1
)
