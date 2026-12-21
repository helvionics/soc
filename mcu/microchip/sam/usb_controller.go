//go:build soc.sam

package sam

import (
	"go.helvionics.tech/soc/hal/usb"
	"go.helvionics.tech/soc/hal/usb/cdc"
	"go.helvionics.tech/soc/hal/usb/descriptor"
)

const cdcLineInfoSize = 7

type USBDevice struct {
	initcomplete         bool
	InitEndpointComplete bool
}

var USBDev = &USBDevice{}

//go:align 4
var udd_ep_control_cache_buffer [256]byte

//go:align 4
var udd_ep_in_cache_buffer [NumberOfUSBEndpoints][64]byte

//go:align 4
var udd_ep_out_cache_buffer [NumberOfUSBEndpoints][64]byte

var usbEndpointDescriptors [NumberOfUSBEndpoints]descriptor.Device

type samUSBController struct{}

var usbController = &samUSBController{}

// InitUSB registers the SAM USB controller, enables USB CDC, and configures USB.
func InitUSB() {
	usb.RegisterController(usbController)
	cdc.EnableUSBCDC()
	usbController.Configure()
}

func (*samUSBController) Configure()                            { USBDev.Configure(UARTConfig{}) }
func (*samUSBController) InitEndpoint(ep, config uint32)        { initEndpoint(ep, config) }
func (*samUSBController) HandleSetAddress(setup usb.Setup) bool { return handleUSBSetAddress(setup) }
func (*samUSBController) SendPacket(ep uint32, data []byte)     { sendUSBPacket(ep, data) }
func (*samUSBController) SendInPacket(ep uint32, data []byte) bool {
	return SendUSBInPacket(ep, data)
}
func (*samUSBController) SendZlp()                 { SendZlp() }
func (*samUSBController) AckOutTransfer(ep uint32) { AckUsbOutTransfer(ep) }
func (*samUSBController) ReceiveControlPacket() ([7]byte, error) {
	return ReceiveUSBControlPacket()
}
func (*samUSBController) SetStallEPIn(ep uint32)    { USBDev.SetStallEPIn(ep) }
func (*samUSBController) SetStallEPOut(ep uint32)   { USBDev.SetStallEPOut(ep) }
func (*samUSBController) ClearStallEPIn(ep uint32)  { USBDev.ClearStallEPIn(ep) }
func (*samUSBController) ClearStallEPOut(ep uint32) { USBDev.ClearStallEPOut(ep) }
func (*samUSBController) Attach()                   { USBDev.Attach() }
func (*samUSBController) Detach()                   { USBDev.Detach() }
func (*samUSBController) EnterBootloader()          { EnterBootloader() }
