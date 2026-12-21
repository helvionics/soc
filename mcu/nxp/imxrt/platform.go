//go:build soc.mimxrt1062

package imxrt

import (
	"device/arm"
	"errors"
	"runtime"
	_ "unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/internal/console"
)

var errNotSupported = errors.New("imxrt: not supported on this chip")

const (
	UART_TX_PIN  = NoPin
	UART_RX_PIN  = NoPin
	SDA_PIN      = NoPin
	SCL_PIN      = NoPin
	SPI0_SCK_PIN = NoPin
	SPI0_SDO_PIN = NoPin
	SPI0_SDI_PIN = NoPin
	SPI_SDI_PIN  = NoPin
	SPI_SDO_PIN  = NoPin
	SPI_SCK_PIN  = NoPin
	SPI_CS_PIN   = NoPin
	SPI1_CS_PIN  = NoPin
	SPI2_CS_PIN  = NoPin
	SPI3_CS_PIN  = NoPin
	hasScheduler = console.HasScheduler
)

func gosched() { runtime.Gosched() }

func HALFlash() hal.BlockDevice  { return nil }
func FlashDataStart() uintptr    { return 0 }
func FlashDataEnd() uintptr      { return 0 }
func HALGetRNG() (uint32, error) { return 0, errNotSupported }
func CPUReset()                  { arm.SystemReset() }
func HALWatchdog() hal.Watchdog  { return nil }
func HALDeepSleep() hal.DeepSleep { return nil }
func PSRAM() []byte              { return nil }

func boardInit0()
func boardInit1()

//go:linkname platformInit0 runtime.platformInit0
//go:noheap
func platformInit0() {
	irq := arm.DisableInterrupts()
	initSystem()
	initClocks()
	initCache()
	initPeripherals()
	arm.EnableInterrupts(irq)
	boardInit0()
}

//go:linkname platformInit1 runtime.platformInit1
func platformInit1() {
	boardInit1()
}
