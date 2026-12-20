//go:build soc.stm32f4 || soc.stm32h7

package stm32

import (
	"github.com/helvionics/soc/hal/usb"
	"github.com/helvionics/soc/hal/usb/cdc"
)


const cdcLineInfoSize = 7

type USBDevice struct {
	initcomplete         bool
	InitEndpointComplete bool
}

var USBDev = &USBDevice{}

var (
	udd_ep_control_cache_buffer [256]byte
	udd_ep_in_cache_buffer      [NumberOfUSBEndpoints][64]byte
	udd_ep_out_cache_buffer     [NumberOfUSBEndpoints][64]byte
)

type stm32USBController struct{}

var usbController = &stm32USBController{}

// InitUSB registers the STM32 OTG-FS USB controller, enables USB CDC, and configures USB.
func InitUSB() {
	usb.RegisterController(usbController)
	cdc.EnableUSBCDC()
	usbController.Configure()
}

func (*stm32USBController) Configure()                            { USBDev.Configure(UARTConfig{}) }
func (*stm32USBController) InitEndpoint(ep, config uint32)        { initEndpoint(ep, config) }
func (*stm32USBController) HandleSetAddress(setup usb.Setup) bool { return handleUSBSetAddress(setup) }
func (*stm32USBController) SendPacket(ep uint32, data []byte)     { sendUSBPacket(ep, data) }
func (*stm32USBController) SendInPacket(ep uint32, data []byte) bool {
	return SendUSBInPacket(ep, data)
}
func (*stm32USBController) SendZlp()                             { SendZlp() }
func (*stm32USBController) AckOutTransfer(ep uint32)             { AckUsbOutTransfer(ep) }
func (*stm32USBController) ReceiveControlPacket() ([7]byte, error) {
	return ReceiveUSBControlPacket()
}
func (*stm32USBController) SetStallEPIn(ep uint32)    { USBDev.SetStallEPIn(ep) }
func (*stm32USBController) SetStallEPOut(ep uint32)   { USBDev.SetStallEPOut(ep) }
func (*stm32USBController) ClearStallEPIn(ep uint32)  { USBDev.ClearStallEPIn(ep) }
func (*stm32USBController) ClearStallEPOut(ep uint32) { USBDev.ClearStallEPOut(ep) }
func (*stm32USBController) Attach()                   { USBDev.Attach() }
func (*stm32USBController) Detach()                   { USBDev.Detach() }
func (*stm32USBController) EnterBootloader()          { EnterBootloader() }
