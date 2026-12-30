package usb

import (
	"errors"
	_ "unsafe"

	"go.helvionics.tech/soc/hal"
	"go.helvionics.tech/soc/hal/usb/descriptor"
)

const MaxUSBEndpoints = 16

// Controller is implemented by an SoC USB peripheral driver (e.g., mcu/raspberrypi/rp2)
// and registered via RegisterController.
type Controller interface {
	Configure()
	InitEndpoint(ep, config uint32)
	HandleSetAddress(setup Setup) bool
	SendPacket(ep uint32, data []byte)
	SendInPacket(ep uint32, data []byte) bool
	SendZlp()
	AckOutTransfer(ep uint32)
	ReceiveControlPacket() ([7]byte, error)
	SetStallEPIn(ep uint32)
	SetStallEPOut(ep uint32)
	ClearStallEPIn(ep uint32)
	ClearStallEPOut(ep uint32)
	EnterBootloader()
}

// BootloaderScheduler may be implemented by a Controller that delays a 1200-baud
// reset until the host completes its pending USB control requests.
type BootloaderScheduler interface {
	ScheduleBootloader()
	CancelBootloader()
}

var controller Controller

// ResetConfiguration clears the active USB configuration on bus reset.
func ResetConfiguration() {
	usbStopConfiguration()
	usbConfiguration = 0
	usbSetInterface = 0
	isEndpointHalt = false
	isRemoteWakeUpEnabled = false
}

// RegisterController binds the active SoC USB hardware controller.
func RegisterController(c Controller) {
	controller = c
}

// UARTConfig is a placeholder for Serialer.Configure compatibility.
type UARTConfig struct{}

// Serialer is implemented by USB CDC serial devices.
type Serialer interface {
	WriteByte(c byte) error
	Write(data []byte) (n int, err error)
	Configure(config UARTConfig) error
	Buffered() int
	ReadByte() (byte, error)
	DTR() bool
	RTS() bool
}

// BlockDevice is a raw storage device, such as on-chip flash or a RAM disk.
type BlockDevice = hal.BlockDevice

type USBDevice struct {
	InitComplete         bool
	InitEndpointComplete bool
}

func (dev *USBDevice) SetStallEPIn(ep uint32) {
	if controller != nil {
		controller.SetStallEPIn(ep)
	}
}

func (dev *USBDevice) SetStallEPOut(ep uint32) {
	if controller != nil {
		controller.SetStallEPOut(ep)
	}
}

func (dev *USBDevice) ClearStallEPIn(ep uint32) {
	if controller != nil {
		controller.ClearStallEPIn(ep)
	}
}

func (dev *USBDevice) ClearStallEPOut(ep uint32) {
	if controller != nil {
		controller.ClearStallEPOut(ep)
	}
}

type usbEndpointEntry struct {
	Endpoint uint32
	Config   uint32
}

var (
	USBDev = &USBDevice{}
	USBCDC Serialer

	endPoints = []usbEndpointEntry{
		{
			Endpoint: CONTROL_ENDPOINT,
			Config:   ENDPOINT_TYPE_CONTROL,
		},
	}

	DefaultVendorID     uint16 = 0x2E8A
	DefaultProductID    uint16 = 0x000A
	DefaultManufacturer        = "Raspberry Pi"
	DefaultProduct             = "Pico"
)

//go:linkname cdcReset go.helvionics.tech/soc/hal/usb/cdc.reset
func cdcReset()

//go:linkname cdcStop go.helvionics.tech/soc/hal/usb/cdc.stop
func cdcStop()

var usbDescriptor descriptor.Descriptor

// usbDeinitEndpoints releases the data endpoints before SET_CONFIGURATION.
// Ports that do not set it reinitialize endpoints in place.
var usbDeinitEndpoints func() bool

func usbVendorID() uint16 {
	if VendorID != 0 {
		return VendorID
	}
	return DefaultVendorID
}

func usbProductID() uint16 {
	if ProductID != 0 {
		return ProductID
	}
	return DefaultProductID
}

func usbManufacturer() string {
	if Manufacturer != "" {
		return Manufacturer
	}
	return DefaultManufacturer
}

func usbProduct() string {
	if Product != "" {
		return Product
	}
	return DefaultProduct
}

func usbSerial() string {
	if Serial != "" {
		return Serial
	}
	return ""
}

var (
	ErrUSBReadTimeout  = errors.New("USB read timeout")
	ErrUSBBytesRead    = errors.New("USB invalid number of bytes read")
	ErrUSBBytesWritten = errors.New("USB invalid number of bytes written")
)

var (
	isEndpointHalt        = false
	isRemoteWakeUpEnabled = false

	usbConfiguration uint8
	usbSetInterface  uint8
)

var usbTransBuffer [255]uint8

var (
	usbTxHandler    [MaxUSBEndpoints]func()
	usbRxHandler    [MaxUSBEndpoints]func([]byte) bool
	usbSetupHandler [NumberOfInterfaces]func(Setup) bool
	usbResetHandler [NumberOfInterfaces]func()
	usbStopHandler  [NumberOfInterfaces]func()
	usbStallHandler [MaxUSBEndpoints]func(Setup) bool
)

var usbLangInfo = [4]byte{
	0x04,
	0x03,
	0x09, 0x04,
}

// SendUSBInPacket sends a packet on the given IN endpoint.
func SendUSBInPacket(ep uint32, data []byte) bool {
	if controller == nil {
		return false
	}
	return controller.SendInPacket(ep, data)
}

// SendZlp sends a zero-length packet on EP0.
func SendZlp() {
	if controller != nil {
		controller.SendZlp()
	}
}

// AckUsbOutTransfer re-arms the OUT endpoint after buffered data is consumed.
func AckUsbOutTransfer(ep uint32) {
	if controller != nil {
		controller.AckOutTransfer(ep)
	}
}

// ReceiveUSBControlPacket receives a control OUT data packet on EP0.
func ReceiveUSBControlPacket() ([7]byte, error) {
	if controller == nil {
		return [7]byte{}, ErrUSBReadTimeout
	}
	return controller.ReceiveControlPacket()
}

// EnterBootloader reboots the target into its ROM USB bootloader.
func EnterBootloader() {
	if controller != nil {
		controller.EnterBootloader()
	}
}

// ScheduleBootloader schedules or immediately performs a reset into the USB bootloader.
func ScheduleBootloader() {
	if controller == nil {
		return
	}
	if s, ok := controller.(BootloaderScheduler); ok {
		s.ScheduleBootloader()
		return
	}
	controller.EnterBootloader()
}

// CancelBootloader cancels a scheduled reset into the USB bootloader, if supported.
func CancelBootloader() {
	if s, ok := controller.(BootloaderScheduler); ok {
		s.CancelBootloader()
	}
}

// HandleSetup dispatches a class/vendor SETUP packet to the registered interface handler.
func HandleSetup(setup Setup) bool {
	if setup.WIndex < uint16(len(usbSetupHandler)) && usbSetupHandler[setup.WIndex] != nil {
		return usbSetupHandler[setup.WIndex](setup)
	}
	return false
}

// HandleRx dispatches an OUT packet on ep. Returns true if the endpoint should be re-armed immediately.
func HandleRx(ep uint32, buf []byte) bool {
	if ep < MaxUSBEndpoints && usbRxHandler[ep] != nil {
		return usbRxHandler[ep](buf)
	}
	return true
}

// HandleTx dispatches an IN completion notification on ep.
func HandleTx(ep uint32) {
	if ep < MaxUSBEndpoints && usbTxHandler[ep] != nil {
		usbTxHandler[ep]()
	}
}

func sendDescriptor(setup Setup) {
	switch setup.WValueH {
	case descriptor.TypeConfiguration:
		sendDescriptorData(usbDescriptor.Configuration, setup.WLength)
		return

	case descriptor.TypeDevice:
		usbDescriptor.Configure(usbVendorID(), usbProductID())
		sendDescriptorData(usbDescriptor.Device, setup.WLength)
		return

	case descriptor.TypeString:
		switch setup.WValueL {
		case 0:
			sendDescriptorData(usbLangInfo[:], setup.WLength)
		case IPRODUCT:
			sendDescriptorString(usbProduct(), setup.WLength)
		case IMANUFACTURER:
			sendDescriptorString(usbManufacturer(), setup.WLength)
		case ISERIAL:
			serial := usbSerial()
			if len(serial) == 0 {
				SendZlp()
			} else {
				sendDescriptorString(serial, setup.WLength)
			}
		}
		return
	case descriptor.TypeHIDReport:
		if h, ok := usbDescriptor.HID[setup.WIndex]; ok {
			sendDescriptorData(h, setup.WLength)
			return
		}
	case descriptor.TypeDeviceQualifier:
		USBDev.SetStallEPIn(0)
		return
	}

	SendZlp()
}

func sendDescriptorString(data string, maxLen uint16) {
	if maxLen < 2 {
		SendZlp()
		return
	}
	maxEncBytes := min(len(usbTransBuffer), int(maxLen))
	buf := usbTransBuffer[:min(2*len(data)+2, maxEncBytes)]
	hdr, body := buf[:2], buf[2:]
	hdr[0] = byte(2*len(data) + 2)
	hdr[1] = descriptor.TypeString
	limit := min(len(data), len(body)/2)
	for i := 0; i < limit; i++ {
		body[2*i] = byte(data[i])
		body[2*i+1] = 0
	}
	controller.SendPacket(0, buf)
}

// HandleStandardSetup processes USB standard device/interface/endpoint SETUP requests.
func HandleStandardSetup(setup Setup) bool {
	switch setup.BRequest {
	case GET_STATUS:
		usbTransBuffer[0] = 0
		usbTransBuffer[1] = 0
		if setup.BmRequestType != 0 && isEndpointHalt {
			usbTransBuffer[0] = 1
		}
		sendDescriptorData(usbTransBuffer[:2], setup.WLength)
		return true

	case CLEAR_FEATURE:
		if setup.WValueL == 1 {
			isRemoteWakeUpEnabled = false
		} else if setup.WValueL == 0 {
			if idx := setup.WIndex & 0x7F; idx < MaxUSBEndpoints && usbStallHandler[idx] != nil {
				return usbStallHandler[idx](setup)
			}
			isEndpointHalt = false
		}
		SendZlp()
		return true

	case SET_FEATURE:
		if setup.WValueL == 1 {
			isRemoteWakeUpEnabled = true
		} else if setup.WValueL == 0 {
			if idx := setup.WIndex & 0x7F; idx < MaxUSBEndpoints && usbStallHandler[idx] != nil {
				return usbStallHandler[idx](setup)
			}
			isEndpointHalt = true
		}
		SendZlp()
		return true

	case SET_ADDRESS:
		return controller.HandleSetAddress(setup)

	case GET_DESCRIPTOR:
		sendDescriptor(setup)
		return true

	case SET_DESCRIPTOR:
		return false

	case GET_CONFIGURATION:
		usbTransBuffer[0] = usbConfiguration
		sendDescriptorData(usbTransBuffer[:1], setup.WLength)
		return true

	case SET_CONFIGURATION:
		return usbSetConfiguration(setup)

	case GET_INTERFACE:
		usbTransBuffer[0] = usbSetInterface
		sendDescriptorData(usbTransBuffer[:1], setup.WLength)
		return true

	case SET_INTERFACE:
		usbSetInterface = setup.WValueL
		SendZlp()
		return true

	default:
		return true
	}
}

func usbSetConfiguration(setup Setup) bool {
	if setup.BmRequestType != REQUEST_HOSTTODEVICE || setup.WValueH != 0 ||
		setup.WIndex != 0 || setup.WLength != 0 {
		return false
	}
	config := setup.WValueL
	if config != 0 &&
		(len(usbDescriptor.Configuration) < 9 ||
			config != usbDescriptor.Configuration[5]) {
		return false
	}

	usbStopConfiguration()
	if usbDeinitEndpoints != nil && !usbDeinitEndpoints() {
		usbUpdateConfigurationState(0, false)
		return false
	}
	if config != 0 {
		for _, entry := range endPoints {
			if entry.Endpoint != CONTROL_ENDPOINT {
				controller.InitEndpoint(entry.Endpoint, entry.Config)
			}
		}
	}

	usbUpdateConfigurationState(config, config == 0 || config != usbConfiguration)
	if config != 0 {
		usbStartConfiguration()
	}
	SendZlp()
	return true
}

// HandleBusReset stops the active configuration and clears its state. A
// controller calls it when the host resets the bus.
func HandleBusReset() {
	usbStopConfiguration()
	usbUpdateConfigurationState(0, true)
}

func usbUpdateConfigurationState(config uint8, clearRemoteWakeUp bool) {
	usbConfiguration = config
	usbSetInterface = 0
	isEndpointHalt = false
	if clearRemoteWakeUp {
		isRemoteWakeUpEnabled = false
	}
}

func usbStartConfiguration() {
	USBDev.InitEndpointComplete = true
	for _, h := range usbResetHandler {
		if h != nil {
			h()
		}
	}
}

func usbStopConfiguration() {
	USBDev.InitEndpointComplete = false
	for _, h := range usbStopHandler {
		if h != nil {
			h()
		}
	}
}

func sendDescriptorData(data []byte, maxLen uint16) {
	data = lenToCap(data)
	data = data[:min(len(data), 256, int(maxLen))]
	controller.SendPacket(0, data)
}

//go:nobounds
func lenToCap(b []byte) []byte {
	return b[:len(b):len(b)]
}

func EnableCDC(txHandler func(), rxHandler func([]byte) bool, setupHandler func(Setup) bool) {
	if len(usbDescriptor.Device) == 0 {
		usbDescriptor = descriptor.CDC
	}
	ConfigureUSBEndpoint(usbDescriptor,
		[]EndpointConfig{
			{
				Index: CDC_ENDPOINT_ACM,
				IsIn:  true,
				Type:  ENDPOINT_TYPE_INTERRUPT,
			},
			{
				Index:          CDC_ENDPOINT_OUT,
				IsIn:           false,
				Type:           ENDPOINT_TYPE_BULK,
				DelayRxHandler: rxHandler,
			},
			{
				Index:     CDC_ENDPOINT_IN,
				IsIn:      true,
				Type:      ENDPOINT_TYPE_BULK,
				TxHandler: txHandler,
			},
		},
		[]SetupConfig{
			{
				Index:        CDC_ACM_INTERFACE,
				Handler:      setupHandler,
				ResetHandler: cdcReset,
				StopHandler:  cdcStop,
			},
		})
}

func ConfigureUSBEndpoint(desc descriptor.Descriptor, epSettings []EndpointConfig, setup []SetupConfig) {
	usbDescriptor = desc

	for _, ep := range epSettings {
		if ep.IsIn {
			endPoints = append(endPoints, usbEndpointEntry{
				Endpoint: uint32(ep.Index),
				Config:   uint32(ep.Type | EndpointIn),
			})
			if ep.TxHandler != nil {
				usbTxHandler[ep.Index] = ep.TxHandler
			}
		} else {
			endPoints = append(endPoints, usbEndpointEntry{
				Endpoint: uint32(ep.Index),
				Config:   uint32(ep.Type | EndpointOut),
			})
			if ep.RxHandler != nil {
				usbRxHandler[ep.Index] = func(b []byte) bool {
					ep.RxHandler(b)
					return true
				}
			} else if ep.DelayRxHandler != nil {
				usbRxHandler[ep.Index] = ep.DelayRxHandler
			}
		}
		if ep.StallHandler != nil {
			usbStallHandler[ep.Index] = ep.StallHandler
		}
	}

	for _, s := range setup {
		usbSetupHandler[s.Index] = s.Handler
		if s.ResetHandler != nil {
			usbResetHandler[s.Index] = s.ResetHandler
		}
		if s.StopHandler != nil {
			usbStopHandler[s.Index] = s.StopHandler
		}
	}
}
