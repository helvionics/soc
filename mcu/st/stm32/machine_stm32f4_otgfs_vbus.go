//go:build soc.stm32f4 && (soc.stm32f429 || soc.stm32f427 || soc.stm32f411 || soc.stm32f407 || soc.stm32f405 || soc.stm32f401)

package stm32

import stm32 "github.com/helvionics/soc/mcu/st/stm32/reg"

// initOTGFSPHY enables the STM32F4 OTG FS PHY and bypasses VBUS sensing.
// GCCFG.PWRDWN deactivates the PHY power-down; NOVBUSSENS skips the VBUS pin
// check so boards without PA9 connected to VBUS still enumerate.
func initOTGFSPHY() {
	stm32.OTG_FS_GLOBAL.GCCFG.Set(
		stm32.USB_OTG_FS_GCCFG_PWRDWN | // enable FS PHY
			stm32.USB_OTG_FS_GCCFG_NOVBUSSENS, // bypass VBUS sensing
	)
}
