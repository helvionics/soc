//go:build soc.esp32c5

package esp32

import (
	"device/riscv"
	"runtime/interrupt"
	"runtime/volatile"
	"unsafe"

	esp "go.helvionics.tech/soc/mcu/espressif/esp32/reg"
)

const (
	timerDivider = 6
	nsPerTick    = 125
	timerConfig  = esp.TIMG_T_CONFIG_EN | esp.TIMG_T_CONFIG_INCREASE | timerDivider<<esp.TIMG_T_CONFIG_DIVIDER_Pos
	clicAttr     = esp.CLICAttrLevel
)

func clicCurrentCPU() uint32 { return 0 }

//go:linkname platformPreinit runtime.platformPreinit
//go:noheap
func platformPreinit() {
	esp.TIMG0.WDTWPROTECT.Set(0x50D83AA1)
	esp.TIMG0.WDTCONFIG0.Set(0)
	esp.TIMG1.WDTWPROTECT.Set(0x50D83AA1)
	esp.TIMG1.WDTCONFIG0.Set(0)
	esp.LP_WDT.WDTWPROTECT.Set(0x50D83AA1)
	esp.LP_WDT.WDTCONFIG0.Set(0)
	esp.LP_WDT.SWD_WPROTECT.Set(0x50D83AA1)
	esp.LP_WDT.SWD_CONF.SetBits(esp.LP_WDT_SWD_CONF_SWD_DISABLE)

	initAPM()
	setCPUClock(0, 0, 0)
	initBBPLL()
	setCPUClock(3, 0, 5)
}

// InitPlatform0 configures interrupts and timers.
// Must be called from the board's runtime.platformInit0 before heap init.
//
//go:noheap
func InitPlatform0() {
	esp.PCR.TIMERGROUP[0].SetCONF_CLK_EN(1)
	esp.PCR.TIMERGROUP[0].SetTIMER_CLK_CONF_TIMER_CLK_SEL(0)
	esp.PCR.TIMERGROUP[0].SetTIMER_CLK_CONF_TIMER_CLK_EN(1)

	interruptInit()
	initTimer()
	initTimerInterruptC5()
}

// InitPlatform1 performs post-heap SoC initialization (no-op on ESP32-C5).
func InitPlatform1() {}

func initTimerInterruptC5() {
	esp.INTERRUPT_CORE0.CORE_0_INTR_MAP[esp.IRQ_TG0_T0_LEVEL].Set(timerAlarmCPUInterrupt + esp.CLICExtIntrNumOffset)
	esp.TIMG0.INT_ENA.SetBits(esp.TIMG_INT_ENA_T0)
	interrupt.New(timerAlarmCPUInterrupt, func(interrupt.Interrupt) {
		esp.TIMG0.INT_CLR.Set(esp.TIMG_INT_CLR_T0)
	})
	mie := riscv.DisableInterrupts()
	esp.CLIC.ClearPending(timerAlarmCPUInterrupt)
	esp.CLIC.SetAttr(timerAlarmCPUInterrupt, esp.CLICAttrEdge)
	esp.CLIC.SetPriority(timerAlarmCPUInterrupt, 10)
	riscv.Fence()
	esp.CLIC.SetEnable(timerAlarmCPUInterrupt, true)
	riscv.EnableInterrupts(mie)
}

//go:linkname platformSleep runtime.platformSleep
func platformSleep(ticks uint64) {
	FlushSerial()
	target := readTimerTicks() + ticks
	for readTimerTicks() < target {
		interruptPending.Set(0)
		esp.TIMG0.T[0].ALARMLO.Set(uint32(target))
		esp.TIMG0.T[0].ALARMHI.Set(uint32(target >> 32))
		esp.TIMG0.T[0].CONFIG.SetBits(esp.TIMG_T_CONFIG_ALARM_EN)
		for interruptPending.Get() == 0 {
			if readTimerTicks() >= target {
				return
			}
		}
	}
}

func initAPM() {
	for _, addr := range [...]uintptr{0x600990c4, 0x600998c4, 0x600b38c4, 0x6009a0c4} {
		(*volatile.Register32)(unsafe.Pointer(addr)).Set(0)
	}
	const masters = 0x03ce017f
	for id := uintptr(0); id < 32; id++ {
		if masters>>id&1 != 0 {
			(*volatile.Register32)(unsafe.Pointer(0x60098000 + id*4)).Set(0)
		}
	}
	esp.LP_TEE.M0_MODE_CTRL.Set(0)
}

func setCPUClock(src, cpuDiv, ahbDiv uint32) {
	esp.PCR.SetCPU_FREQ_CONF_CPU_DIV_NUM(cpuDiv)
	esp.PCR.SetAHB_FREQ_CONF_AHB_DIV_NUM(ahbDiv)
	esp.PCR.SetSYSCLK_CONF_SOC_CLK_SEL(src)
	esp.PCR.SetBUS_CLK_UPDATE_BUS_CLOCK_UPDATE(1)
	for esp.PCR.GetBUS_CLK_UPDATE_BUS_CLOCK_UPDATE() != 0 {
	}
}

const (
	bbpllStopForceHigh = 1 << 2
	bbpllStopForceLow  = 1 << 3
	bbpllCalDone       = 1 << 24
)

func initBBPLL() {
	const active = 1 << 2
	esp.PMU.SetHP_ACTIVE_ICG_MODEM_HP_ACTIVE_DIG_ICG_MODEM_CODE(2)
	esp.MODEM_SYSCON.SetCLK_CONF_POWER_ST_CLK_MODEM_APB_ST_MAP(esp.MODEM_SYSCON.GetCLK_CONF_POWER_ST_CLK_MODEM_APB_ST_MAP() | active)
	esp.MODEM_LPCON.SetCLK_CONF_POWER_ST_CLK_I2C_MST_ST_MAP(esp.MODEM_LPCON.GetCLK_CONF_POWER_ST_CLK_I2C_MST_ST_MAP() | active)
	esp.MODEM_LPCON.SetCLK_CONF_POWER_ST_CLK_LP_APB_ST_MAP(esp.MODEM_LPCON.GetCLK_CONF_POWER_ST_CLK_LP_APB_ST_MAP() | active)
	esp.PMU.SetIMM_MODEM_ICG_UPDATE_DIG_ICG_MODEM_EN(1)
	esp.PMU.SetIMM_SLEEP_SYSCLK_UPDATE_DIG_ICG_SWITCH(1)
	esp.MODEM_LPCON.SetCLK_CONF_CLK_I2C_MST_EN(1)
	esp.MODEM_LPCON.SetCLK_CONF_FORCE_ON_CLK_I2C_MST_FO(1)
	esp.MODEM_SYSCON.SetCLK_CONF_CLK_I2C_MST_SEL_160M(1)

	esp.PMU.SetIMM_HP_CK_POWER_TIE_HIGH_XPD_BB_I2C(1)
	esp.PMU.SetIMM_HP_CK_POWER_TIE_HIGH_XPD_BBPLL(1)
	esp.PMU.SetIMM_HP_CK_POWER_TIE_HIGH_XPD_BBPLL_I2C(1)
	esp.PMU.SetIMM_HP_CK_POWER_TIE_HIGH_GLOBAL_BBPLL_ICG(1)

	conf0 := &esp.I2C_ANA_MST.ANA_CONF0
	conf0.ClearBits(bbpllStopForceHigh)
	conf0.SetBits(bbpllStopForceLow)

	bbpllWrite(2, 7, 0, 5<<4|1)
	bbpllWrite(3, 7, 0, 10)
	bbpllWrite(5, 2, 0, 1)
	bbpllWrite(5, 6, 4, 1)
	bbpllWrite(6, 7, 6, 1)
	bbpllWrite(6, 5, 4, 3)
	bbpllWrite(9, 1, 0, 3)

	for conf0.Get()&bbpllCalDone == 0 {
	}
	ets_delay_us(10)
	conf0.ClearBits(bbpllStopForceLow)
	conf0.SetBits(bbpllStopForceHigh)
}

//export ets_delay_us
func ets_delay_us(us uint32)

func bbpllWrite(reg, msb, lsb, data uint8) {
	const (
		block  = 0x66
		mstSel = 1 << 9
		rdMask = ^uint32(1<<7) & 0xffffff
		busy   = 1 << 25
		wrCntl = 1 << 24
	)
	esp.I2C_ANA_MST.ANA_CONF1.Set(rdMask)
	ctrl := &esp.I2C_ANA_MST.I2C1_CTRL
	if esp.I2C_ANA_MST.ANA_CONF2.Get()&mstSel != 0 {
		ctrl = &esp.I2C_ANA_MST.I2C0_CTRL
	}
	for ctrl.Get()&busy != 0 {
	}
	ctrl.Set(block | uint32(reg)<<8)
	for ctrl.Get()&busy != 0 {
	}
	mask := uint32(1<<(msb-lsb+1)-1) << lsb
	val := (ctrl.Get()>>16)&0xff&^mask | uint32(data)<<lsb&mask
	ctrl.Set(block | uint32(reg)<<8 | wrCntl | val<<16)
	for ctrl.Get()&busy != 0 {
	}
}
