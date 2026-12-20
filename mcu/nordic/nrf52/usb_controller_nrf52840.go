//go:build soc.nrf52840

package nrf52

import (
	"github.com/helvionics/soc/hal/usb"
	"github.com/helvionics/soc/hal/usb/cdc"
)

type nrf52840USBController struct{}

var usbController = &nrf52840USBController{}

// InitUSB registers the nRF52840 USBD controller, enables USB CDC, and configures USB.
func InitUSB() {
	usb.RegisterController(usbController)
	cdc.EnableUSBCDC()
	usbController.Configure()
}

func (*nrf52840USBController) Configure()                            { USBDev.Configure(UARTConfig{}) }
func (*nrf52840USBController) InitEndpoint(ep, config uint32)        { initEndpoint(ep, config) }
func (*nrf52840USBController) HandleSetAddress(setup usb.Setup) bool { return handleUSBSetAddress(setup) }
func (*nrf52840USBController) SendPacket(ep uint32, data []byte)     { sendUSBPacket(ep, data) }
func (*nrf52840USBController) SendInPacket(ep uint32, data []byte) bool {
	return SendUSBInPacket(ep, data)
}
func (*nrf52840USBController) SendZlp()                             { SendZlp() }
func (*nrf52840USBController) AckOutTransfer(ep uint32)             { AckUsbOutTransfer(ep) }
func (*nrf52840USBController) ReceiveControlPacket() ([7]byte, error) {
	return ReceiveUSBControlPacket()
}
func (*nrf52840USBController) SetStallEPIn(ep uint32)    { USBDev.SetStallEPIn(ep) }
func (*nrf52840USBController) SetStallEPOut(ep uint32)   { USBDev.SetStallEPOut(ep) }
func (*nrf52840USBController) ClearStallEPIn(ep uint32)  { USBDev.ClearStallEPIn(ep) }
func (*nrf52840USBController) ClearStallEPOut(ep uint32) { USBDev.ClearStallEPOut(ep) }
func (*nrf52840USBController) Attach()                   { USBDev.Attach() }
func (*nrf52840USBController) Detach()                   { USBDev.Detach() }
func (*nrf52840USBController) EnterBootloader()          { EnterBootloader() }
