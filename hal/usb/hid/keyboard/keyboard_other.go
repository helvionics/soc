//go:build !soc.avr

package keyboard

import "go.helvionics.tech/soc/hal/usb/hid"

func (kb *keyboard) queue(b []byte) {
	if kb.waitTxc {
		kb.buf.Put(b)
	} else {
		kb.waitTxc = true
		hid.SendUSBPacket(b)
	}
}

func asciiKeycode(i uint16) Keycode    { return ascii[i] }
func iso88591Keycode(i uint16) Keycode { return iso88591[i] }
