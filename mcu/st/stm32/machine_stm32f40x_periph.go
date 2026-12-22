//go:build soc.stm32f4 && (soc.stm32f405 || soc.stm32f407 || soc.stm32f469)

package stm32

// This file contains stm32f4 peripheral implementations for chips that have the
// full set of F4 peripherals (F405, F407, F469). Chips with fewer peripherals
// (e.g. F401) use machine_stm32f401_periph.go instead.

import (
	stm32 "go.helvionics.tech/soc/mcu/st/stm32/reg"
	"runtime/interrupt"
	"runtime/volatile"
	"unsafe"
)

func (p Pin) getPort() *stm32.GPIO_Type {
	switch p / 16 {
	case 0:
		return stm32.GPIOA
	case 1:
		return stm32.GPIOB
	case 2:
		return stm32.GPIOC
	case 3:
		return stm32.GPIOD
	case 4:
		return stm32.GPIOE
	case 5:
		return stm32.GPIOF
	case 6:
		return stm32.GPIOG
	case 7:
		return stm32.GPIOH
	case 8:
		return stm32.GPIOI
	case 9:
		return stm32.GPIOJ
	case 10:
		return stm32.GPIOK
	default:
		panic("machine: unknown port")
	}
}

// Enable peripheral clock
func enableAltFuncClock(bus unsafe.Pointer) {
	switch bus {
	case unsafe.Pointer(stm32.DAC):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_DACEN)
	case unsafe.Pointer(stm32.PWR):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_PWREN)
	case unsafe.Pointer(stm32.CAN2):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_CAN2EN)
	case unsafe.Pointer(stm32.CAN1):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_CAN1EN)
	case unsafe.Pointer(stm32.I2C3):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_I2C3EN)
	case unsafe.Pointer(stm32.I2C2):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_I2C2EN)
	case unsafe.Pointer(stm32.I2C1):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_I2C1EN)
	case unsafe.Pointer(stm32.UART5):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_UART5EN)
	case unsafe.Pointer(stm32.UART4):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_UART4EN)
	case unsafe.Pointer(stm32.USART3):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_USART3EN)
	case unsafe.Pointer(stm32.USART2):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_USART2EN)
	case unsafe.Pointer(stm32.SPI3):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_SPI3EN)
	case unsafe.Pointer(stm32.SPI2):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_SPI2EN)
	case unsafe.Pointer(stm32.WWDG):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_WWDGEN)
	case unsafe.Pointer(stm32.TIM14):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_TIM14EN)
	case unsafe.Pointer(stm32.TIM13):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_TIM13EN)
	case unsafe.Pointer(stm32.TIM12):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_TIM12EN)
	case unsafe.Pointer(stm32.TIM7):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_TIM7EN)
	case unsafe.Pointer(stm32.TIM6):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_TIM6EN)
	case unsafe.Pointer(stm32.TIM5):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_TIM5EN)
	case unsafe.Pointer(stm32.TIM4):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_TIM4EN)
	case unsafe.Pointer(stm32.TIM3):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_TIM3EN)
	case unsafe.Pointer(stm32.TIM2):
		stm32.RCC.APB1ENR.SetBits(stm32.RCC_APB1ENR_TIM2EN)
	case unsafe.Pointer(stm32.TIM11):
		stm32.RCC.APB2ENR.SetBits(stm32.RCC_APB2ENR_TIM11EN)
	case unsafe.Pointer(stm32.TIM10):
		stm32.RCC.APB2ENR.SetBits(stm32.RCC_APB2ENR_TIM10EN)
	case unsafe.Pointer(stm32.TIM9):
		stm32.RCC.APB2ENR.SetBits(stm32.RCC_APB2ENR_TIM9EN)
	case unsafe.Pointer(stm32.SYSCFG):
		stm32.RCC.APB2ENR.SetBits(stm32.RCC_APB2ENR_SYSCFGEN)
	case unsafe.Pointer(stm32.SPI1):
		stm32.RCC.APB2ENR.SetBits(stm32.RCC_APB2ENR_SPI1EN)
	case unsafe.Pointer(stm32.SDIO):
		stm32.RCC.APB2ENR.SetBits(stm32.RCC_APB2ENR_SDIOEN)
	case unsafe.Pointer(stm32.ADC3):
		stm32.RCC.APB2ENR.SetBits(stm32.RCC_APB2ENR_ADC3EN)
	case unsafe.Pointer(stm32.ADC2):
		stm32.RCC.APB2ENR.SetBits(stm32.RCC_APB2ENR_ADC2EN)
	case unsafe.Pointer(stm32.ADC1):
		stm32.RCC.APB2ENR.SetBits(stm32.RCC_APB2ENR_ADC1EN)
	case unsafe.Pointer(stm32.USART6):
		stm32.RCC.APB2ENR.SetBits(stm32.RCC_APB2ENR_USART6EN)
	case unsafe.Pointer(stm32.USART1):
		stm32.RCC.APB2ENR.SetBits(stm32.RCC_APB2ENR_USART1EN)
	case unsafe.Pointer(stm32.TIM8):
		stm32.RCC.APB2ENR.SetBits(stm32.RCC_APB2ENR_TIM8EN)
	case unsafe.Pointer(stm32.TIM1):
		stm32.RCC.APB2ENR.SetBits(stm32.RCC_APB2ENR_TIM1EN)
	}
}

// NewTIM6 returns a driver instance for TIM6.
func NewTIM6() *TIM {
	return &TIM{
		Device: stm32.TIM6,
		Channels: [4]TimerChannel{
			TimerChannel{Pins: []PinFunction{}},
			TimerChannel{Pins: []PinFunction{}},
			TimerChannel{Pins: []PinFunction{}},
			TimerChannel{Pins: []PinFunction{}},
		},
	}
}

// NewTIM7 returns a driver instance for TIM7.
func NewTIM7() *TIM {
	return &TIM{
		Device: stm32.TIM7,
		Channels: [4]TimerChannel{
			TimerChannel{Pins: []PinFunction{}},
			TimerChannel{Pins: []PinFunction{}},
			TimerChannel{Pins: []PinFunction{}},
			TimerChannel{Pins: []PinFunction{}},
		},
	}
}

// NewTIM8 returns a driver instance for TIM8.
func NewTIM8() *TIM {
	return &TIM{
		Device: stm32.TIM8,
		Channels: [4]TimerChannel{
			TimerChannel{Pins: []PinFunction{{PC6, AF3_TIM8_9_10_11}, {PI5, AF3_TIM8_9_10_11}}},
			TimerChannel{Pins: []PinFunction{{PC7, AF3_TIM8_9_10_11}, {PI6, AF3_TIM8_9_10_11}}},
			TimerChannel{Pins: []PinFunction{{PC8, AF3_TIM8_9_10_11}, {PI7, AF3_TIM8_9_10_11}}},
			TimerChannel{Pins: []PinFunction{{PC9, AF3_TIM8_9_10_11}, {PI2, AF3_TIM8_9_10_11}}},
		},
	}
}

// NewTIM12 returns a driver instance for TIM12.
func NewTIM12() *TIM {
	return &TIM{
		Device: stm32.TIM12,
		Channels: [4]TimerChannel{
			TimerChannel{Pins: []PinFunction{{PB14, AF9_CAN1_CAN2_TIM12_13_14}, {PH6, AF9_CAN1_CAN2_TIM12_13_14}}},
			TimerChannel{Pins: []PinFunction{{PB15, AF9_CAN1_CAN2_TIM12_13_14}, {PH9, AF9_CAN1_CAN2_TIM12_13_14}}},
			TimerChannel{Pins: []PinFunction{}},
			TimerChannel{Pins: []PinFunction{}},
		},
	}
}

// NewTIM13 returns a driver instance for TIM13.
func NewTIM13() *TIM {
	return &TIM{
		Device: stm32.TIM13,
		Channels: [4]TimerChannel{
			TimerChannel{Pins: []PinFunction{{PA6, AF9_CAN1_CAN2_TIM12_13_14}, {PF8, AF9_CAN1_CAN2_TIM12_13_14}}},
			TimerChannel{Pins: []PinFunction{}},
			TimerChannel{Pins: []PinFunction{}},
			TimerChannel{Pins: []PinFunction{}},
		},
	}
}

// NewTIM14 returns a driver instance for TIM14.
func NewTIM14() *TIM {
	return &TIM{
		Device: stm32.TIM14,
		Channels: [4]TimerChannel{
			TimerChannel{Pins: []PinFunction{{PA7, AF9_CAN1_CAN2_TIM12_13_14}, {PF9, AF9_CAN1_CAN2_TIM12_13_14}}},
			TimerChannel{Pins: []PinFunction{}},
			TimerChannel{Pins: []PinFunction{}},
			TimerChannel{Pins: []PinFunction{}},
		},
	}
}

// timerClock returns the RCC clock enable bit and the input clock of a timer.
func timerClock(dev *stm32.TIM_Type) (enable *volatile.Register32, flag uint32, freq uint64) {
	switch dev {
	case stm32.TIM1:
		return &stm32.RCC.APB2ENR, stm32.RCC_APB2ENR_TIM1EN, APB2_TIM_FREQ
	case stm32.TIM2:
		return &stm32.RCC.APB1ENR, stm32.RCC_APB1ENR_TIM2EN, APB1_TIM_FREQ
	case stm32.TIM3:
		return &stm32.RCC.APB1ENR, stm32.RCC_APB1ENR_TIM3EN, APB1_TIM_FREQ
	case stm32.TIM4:
		return &stm32.RCC.APB1ENR, stm32.RCC_APB1ENR_TIM4EN, APB1_TIM_FREQ
	case stm32.TIM5:
		return &stm32.RCC.APB1ENR, stm32.RCC_APB1ENR_TIM5EN, APB1_TIM_FREQ
	case stm32.TIM6:
		return &stm32.RCC.APB1ENR, stm32.RCC_APB1ENR_TIM6EN, APB1_TIM_FREQ
	case stm32.TIM7:
		return &stm32.RCC.APB1ENR, stm32.RCC_APB1ENR_TIM7EN, APB1_TIM_FREQ
	case stm32.TIM8:
		return &stm32.RCC.APB2ENR, stm32.RCC_APB2ENR_TIM8EN, APB2_TIM_FREQ
	case stm32.TIM9:
		return &stm32.RCC.APB2ENR, stm32.RCC_APB2ENR_TIM9EN, APB2_TIM_FREQ
	case stm32.TIM10:
		return &stm32.RCC.APB2ENR, stm32.RCC_APB2ENR_TIM10EN, APB2_TIM_FREQ
	case stm32.TIM11:
		return &stm32.RCC.APB2ENR, stm32.RCC_APB2ENR_TIM11EN, APB2_TIM_FREQ
	case stm32.TIM12:
		return &stm32.RCC.APB1ENR, stm32.RCC_APB1ENR_TIM12EN, APB1_TIM_FREQ
	case stm32.TIM13:
		return &stm32.RCC.APB1ENR, stm32.RCC_APB1ENR_TIM13EN, APB1_TIM_FREQ
	case stm32.TIM14:
		return &stm32.RCC.APB1ENR, stm32.RCC_APB1ENR_TIM14EN, APB1_TIM_FREQ
	}
	panic("stm32: unknown timer")
}

func (t *TIM) registerUPInterrupt() interrupt.Interrupt {
	switch t.Device {
	case stm32.TIM1:
		tim1Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM1_UP_TIM10, tim1Slot.handleUPInterrupt)
	case stm32.TIM2:
		tim2Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM2, tim2Slot.handleUPInterrupt)
	case stm32.TIM3:
		tim3Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM3, tim3Slot.handleUPInterrupt)
	case stm32.TIM4:
		tim4Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM4, tim4Slot.handleUPInterrupt)
	case stm32.TIM5:
		tim5Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM5, tim5Slot.handleUPInterrupt)
	case stm32.TIM6:
		tim6Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM6_DAC, tim6Slot.handleUPInterrupt)
	case stm32.TIM7:
		tim7Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM7, tim7Slot.handleUPInterrupt)
	case stm32.TIM8:
		tim8Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM8_UP_TIM13, tim8Slot.handleUPInterrupt)
	case stm32.TIM9:
		tim9Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM1_BRK_TIM9, tim9Slot.handleUPInterrupt)
	case stm32.TIM10:
		tim10Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM1_UP_TIM10, tim10Slot.handleUPInterrupt)
	case stm32.TIM11:
		tim11Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM1_TRG_COM_TIM11, tim11Slot.handleUPInterrupt)
	case stm32.TIM12:
		tim12Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM8_BRK_TIM12, tim12Slot.handleUPInterrupt)
	case stm32.TIM13:
		tim13Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM8_UP_TIM13, tim13Slot.handleUPInterrupt)
	case stm32.TIM14:
		tim14Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM8_TRG_COM_TIM14, tim14Slot.handleUPInterrupt)
	}

	return interrupt.Interrupt{}
}

func (t *TIM) registerOCInterrupt() interrupt.Interrupt {
	switch t.Device {
	case stm32.TIM1:
		tim1Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM1_CC, tim1Slot.handleOCInterrupt)
	case stm32.TIM2:
		tim2Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM2, tim2Slot.handleOCInterrupt)
	case stm32.TIM3:
		tim3Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM3, tim3Slot.handleOCInterrupt)
	case stm32.TIM4:
		tim4Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM4, tim4Slot.handleOCInterrupt)
	case stm32.TIM5:
		tim5Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM5, tim5Slot.handleOCInterrupt)
	case stm32.TIM6:
		tim6Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM6_DAC, tim6Slot.handleOCInterrupt)
	case stm32.TIM7:
		tim7Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM7, tim7Slot.handleOCInterrupt)
	case stm32.TIM8:
		tim8Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM8_UP_TIM13, tim8Slot.handleOCInterrupt)
	case stm32.TIM9:
		tim9Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM1_BRK_TIM9, tim9Slot.handleOCInterrupt)
	case stm32.TIM10:
		tim10Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM1_UP_TIM10, tim10Slot.handleOCInterrupt)
	case stm32.TIM11:
		tim11Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM1_TRG_COM_TIM11, tim11Slot.handleOCInterrupt)
	case stm32.TIM12:
		tim12Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM8_BRK_TIM12, tim12Slot.handleOCInterrupt)
	case stm32.TIM13:
		tim13Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM8_UP_TIM13, tim13Slot.handleOCInterrupt)
	case stm32.TIM14:
		tim14Slot.owner = t
		return interrupt.New(stm32.IRQ_TIM8_TRG_COM_TIM14, tim14Slot.handleOCInterrupt)
	}

	return interrupt.Interrupt{}
}

func initRNG() {
	stm32.RCC.AHB2ENR.SetBits(stm32.RCC_AHB2ENR_RNGEN)
	stm32.RNG.CR.SetBits(stm32.RNG_CR_RNGEN)
}
