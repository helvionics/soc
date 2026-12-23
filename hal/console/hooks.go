//go:build baremetal && !qemu && platformhooks

package console

import _ "unsafe"

//go:linkname putchar runtime.putchar
func putchar(c byte) {
	if ready.Load() == 0 {
		return
	}
	_ = active.WriteByte(c)
}

//go:linkname getchar runtime.getchar
func getchar() byte {
	for {
		if ready.Load() != 0 {
			if b, err := active.ReadByte(); err == nil {
				return b
			}
		}
		Yield()
	}
}

//go:linkname buffered runtime.buffered
func buffered() int {
	if ready.Load() == 0 {
		return 0
	}
	return active.Buffered()
}
