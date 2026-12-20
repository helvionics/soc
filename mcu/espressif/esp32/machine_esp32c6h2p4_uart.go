//go:build soc.esp32c5 || soc.esp32c6 || soc.esp32h2 || soc.esp32p4

package esp32

import (
	esp "github.com/helvionics/soc/mcu/espressif/esp32/reg"
	"runtime/volatile"
)

// uartSync copies the configuration registers into the UART core clock domain.
// See ESP-IDF hal/esp32c6/include/hal/uart_ll.h uart_ll_update.
func uartSync(bus *esp.UART_Type) {
	bus.SetREG_UPDATE(1)
	for bus.GetREG_UPDATE() != 0 {
	}
}

func uartDisableRXFlow(bus *esp.UART_Type) {
	bus.SetHWFC_CONF_RX_FLOW_EN(0)
}

type registerSet struct {
	cpuInterrupt     uint32
	interruptMapReg  *volatile.Register32
	gpioMatrixSignal uint32
}
