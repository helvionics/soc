package stm32

import "go.helvionics.tech/soc/hal"

type ResetCause = hal.ResetCause

const (
	ResetUnknown   = hal.ResetUnknown
	ResetPowerOn   = hal.ResetPowerOn
	ResetSoftware  = hal.ResetSoftware
	ResetWatchdog  = hal.ResetWatchdog
	ResetBrownout  = hal.ResetBrownout
	ResetDeepSleep = hal.ResetDeepSleep
	ResetDebug     = hal.ResetDebug
	ResetExternal  = hal.ResetExternal
	ResetOther     = hal.ResetOther
)
