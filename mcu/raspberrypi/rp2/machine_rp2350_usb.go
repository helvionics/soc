//go:build soc.rp2350

package rp2

import (
	"runtime/interrupt"

	"go.helvionics.tech/soc/hal/usb"
	rp "go.helvionics.tech/soc/mcu/raspberrypi/rp2/reg"
)

func (c *rp2USBController) Configure() {
	resetBlock(rp.RESETS_RESET_USBCTRL)
	unresetBlockWait(rp.RESETS_RESET_USBCTRL)

	_usbDPSRAM.clear()

	rp.USB.INTE.Set(0)
	intr := interrupt.New(rp.IRQ_USBCTRL_IRQ, handleUSBIRQ)
	intr.SetPriority(0x00)
	intr.Enable()
	irqSet(rp.IRQ_USBCTRL_IRQ, true)

	rp.USB.USB_MUXING.Set(rp.USB_USB_MUXING_TO_PHY | rp.USB_USB_MUXING_SOFTCON)
	rp.USB.USB_PWR.Set(rp.USB_USB_PWR_VBUS_DETECT | rp.USB_USB_PWR_VBUS_DETECT_OVERRIDE_EN)
	rp.USB.MAIN_CTRL.Set(rp.USB_MAIN_CTRL_CONTROLLER_EN)
	rp.USB.SIE_CTRL.Set(rp.USB_SIE_CTRL_EP0_INT_1BUF)
	rp.USB.INTE.Set(rp.USB_INTE_BUFF_STATUS |
		rp.USB_INTE_BUS_RESET |
		rp.USB_INTE_SETUP_REQ)

	c.Attach()

	// 12.7.2 Disable phy isolation
	rp.USB.SetMAIN_CTRL_PHY_ISO(0x0)
}

func (c *rp2USBController) Attach() {
	rp.USB.SIE_CTRL.SetBits(rp.USB_SIE_CTRL_PULLUP_EN)
}

func (c *rp2USBController) Detach() {
	rp.USB.SIE_CTRL.ClearBits(rp.USB_SIE_CTRL_PULLUP_EN)
}

func handleUSBIRQ(intr interrupt.Interrupt) {
	status := rp.USB.INTS.Get()

	if status&rp.USB_INTS_BUS_RESET != 0 {
		handleUSBBusReset()
		return
	}

	if (status & rp.USB_INTS_SETUP_REQ) > 0 {
		// Retire old data completions before SET_CONFIGURATION can restart the class.
		if !usb.USBDev.InitEndpointComplete {
			rp.USB.BUFF_STATUS.Set(^usbEP0BufferStatusMask)
		}
		rp.USB.SIE_STATUS.Set(rp.USB_SIE_STATUS_SETUP_REC)
		setup := usb.NewSetup(_usbDPSRAM.setupBytes())
		// SETUP supersedes the previous transfer before the handler can arm EP0 IN.
		rp.USB.BUFF_STATUS.Set(usbEP0InBufferStatus)
		discardEP0Continuation()
		if !handleRP2Setup(setup, rp.USB.ADDR_ENDP.HasBits(rp.USB_ADDR_ENDP_ADDRESS_Msk)) {
			usb.USBDev.SetStallEPIn(0)
		}
	}

	if rp.USB.INTS.HasBits(rp.USB_INTS_BUS_RESET) {
		return
	}

	if (status & rp.USB_INTS_BUFF_STATUS) > 0 {
		s2 := rp.USB.BUFF_STATUS.Get()
		rp.USB.BUFF_STATUS.Set(s2)
		if !usb.USBDev.InitEndpointComplete {
			s2 &= usbEP0BufferStatusMask
		}
		if s2 == 0 {
			return
		}
		if s2&usbEP0InBufferStatus != 0 && sendOnEP0DATADONE.offset > 0 {
			ep := uint32(0)
			data := sendOnEP0DATADONE.data
			count := len(data) - sendOnEP0DATADONE.offset
			if count > usb.EndpointPacketSize {
				count = usb.EndpointPacketSize
			}
			sendViaEPIn(ep, data[sendOnEP0DATADONE.offset:], count)
			sendOnEP0DATADONE.offset += count
			if sendOnEP0DATADONE.offset == len(data) {
				sendOnEP0DATADONE.offset = 0
			}
		}

		for i := 0; i < 16; i++ {
			if s2&(1<<(i*2+1)) > 0 {
				buf := handleEndpointRx(uint32(i))
				if usb.HandleRx(uint32(i), buf) {
					ackUSBOutTransfer(uint32(i))
				}
			}
		}

		for i := 0; i < 16; i++ {
			if s2&(1<<(i*2)) > 0 {
				usb.HandleTx(uint32(i))
			}
		}
	}

	if (status & rp.USB_INTS_DEV_SUSPEND) > 0 {
		rp.USB.SIE_STATUS.Set(rp.USB_SIE_STATUS_SUSPENDED)
		bootloaderSuspend()
	}

	// Start of frame, once per millisecond
	if (status & rp.USB_INTS_DEV_SOF) > 0 {
		rp.USB.SOF_RD.Get() // clears the interrupt
		bootloaderFrame()
	}
}

func handleUSBBusReset() {
	// A pending SETUP may have arrived after reset. Leave its interrupt pending.
	rp.USB.SIE_STATUS.Set(rp.USB_SIE_STATUS_BUS_RESET)
	discardEP0Continuation()
	usb.HandleBusReset()
	disableUSBDataEndpoints()
	rp.USB.BUFF_STATUS.Set(rp.USB.BUFF_STATUS.Get())
	rp.USB.ADDR_ENDP.Set(0)
	initEndpoint(0, usb.ENDPOINT_TYPE_CONTROL)
}

func handleUSBSetAddress(setup usb.Setup) bool {
	const ackTimeout = 570

	rp.USB.SIE_STATUS.Set(rp.USB_SIE_STATUS_ACK_REC)
	sendUSBPacket(0, []byte{})

	t := timer.timeElapsed()
	for (rp.USB.SIE_STATUS.Get() & rp.USB_SIE_STATUS_ACK_REC) == 0 {
		if dt := timer.timeElapsed() - t; dt >= ackTimeout {
			return false
		}
	}

	rp.USB.ADDR_ENDP.Set(uint32(setup.WValueL) & rp.USB_ADDR_ENDP_ADDRESS_Msk)
	return true
}

func enableFrameInterrupts() {
	// Clear a suspend state from before the request.
	rp.USB.SIE_STATUS.Set(rp.USB_SIE_STATUS_SUSPENDED)
	rp.USB.INTE.SetBits(rp.USB_INTE_DEV_SOF | rp.USB_INTE_DEV_SUSPEND)
}

func disableFrameInterrupts() {
	rp.USB.INTE.ClearBits(rp.USB_INTE_DEV_SOF | rp.USB_INTE_DEV_SUSPEND)
}

func armEPZeroStall() {
	rp.USB.EP_STALL_ARM.Set(rp.USB_EP_STALL_ARM_EP0_IN)
}
