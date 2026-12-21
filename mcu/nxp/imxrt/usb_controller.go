//go:build soc.mimxrt1062

package imxrt

import (
	"go.helvionics.tech/soc/hal/usb"
	"go.helvionics.tech/soc/hal/usb/cdc"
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

type imxrtUSBController struct{}

var usbController = &imxrtUSBController{}

// InitUSB registers the i.MX RT1062 USB controller, enables USB CDC, and configures USB.
func InitUSB() {
	usb.RegisterController(usbController)
	cdc.EnableUSBCDC()
	usbController.Configure()
}

func (*imxrtUSBController) Configure()                            { USBDev.Configure(UARTConfig{}) }
func (*imxrtUSBController) InitEndpoint(ep, config uint32)        { initEndpoint(ep, config) }
func (*imxrtUSBController) HandleSetAddress(setup usb.Setup) bool { return handleUSBSetAddress(setup) }
func (*imxrtUSBController) SendPacket(ep uint32, data []byte)     { sendUSBPacket(ep, data) }
func (*imxrtUSBController) SendInPacket(ep uint32, data []byte) bool {
	return SendUSBInPacket(ep, data)
}
func (*imxrtUSBController) SendZlp()                 { SendZlp() }
func (*imxrtUSBController) AckOutTransfer(ep uint32) { AckUsbOutTransfer(ep) }
func (*imxrtUSBController) ReceiveControlPacket() ([7]byte, error) {
	return ReceiveUSBControlPacket()
}
func (*imxrtUSBController) SetStallEPIn(ep uint32)    { USBDev.SetStallEPIn(ep) }
func (*imxrtUSBController) SetStallEPOut(ep uint32)   { USBDev.SetStallEPOut(ep) }
func (*imxrtUSBController) ClearStallEPIn(ep uint32)  { USBDev.ClearStallEPIn(ep) }
func (*imxrtUSBController) ClearStallEPOut(ep uint32) { USBDev.ClearStallEPOut(ep) }
func (*imxrtUSBController) Attach()                   { USBDev.Attach() }
func (*imxrtUSBController) Detach()                   { USBDev.Detach() }
func (*imxrtUSBController) EnterBootloader()          { EnterBootloader() }
