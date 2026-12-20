//go:build soc.stm32 && !soc.stm32h7 && !soc.stm32wlx

package stm32

func stm32StandbyWake() bool {
	return false
}
