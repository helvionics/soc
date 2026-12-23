//go:build soc.mimxrt1062

package imxrt

// FlexPWM output pad mappings on MIMXRT1062, from Teensyduino cores/teensy4/pwm.c.
var pwmPins = []pwmPinInfo{
	{PA3, PWM1_1, pwmChannelX, 4},  // [AD_B0_03]
	{PA2, PWM1_0, pwmChannelX, 4},  // [AD_B0_02]
	{PD4, PWM4_2, pwmChannelA, 1},  // [EMC_04]
	{PD5, PWM4_2, pwmChannelB, 1},  // [EMC_05]
	{PD6, PWM2_0, pwmChannelA, 1},  // [EMC_06]
	{PD8, PWM2_1, pwmChannelA, 1},  // [EMC_08]
	{PB10, PWM2_2, pwmChannelA, 2}, // [B0_10]
	{PB17, PWM1_3, pwmChannelB, 6}, // [B1_01]
	{PB16, PWM1_3, pwmChannelA, 6}, // [B1_00]
	{PB11, PWM2_2, pwmChannelB, 2}, // [B0_11]
	{PA24, PWM4_0, pwmChannelA, 1}, // [AD_B1_08]
	{PA25, PWM4_1, pwmChannelA, 1}, // [AD_B1_09]
	{PA12, PWM1_2, pwmChannelX, 4}, // [AD_B0_12]
	{PA13, PWM1_3, pwmChannelX, 4}, // [AD_B0_13]
	{PC18, PWM3_1, pwmChannelB, 1}, // [EMC_32]
	{PD31, PWM3_1, pwmChannelA, 1}, // [EMC_31]
	{PD7, PWM2_0, pwmChannelB, 1},  // [EMC_07]
	{PB18, PWM2_3, pwmChannelA, 6}, // [B1_02]
	{PB19, PWM2_3, pwmChannelB, 6}, // [B1_03]
	{PC15, PWM1_1, pwmChannelB, 1}, // [SD_B0_03]
	{PC14, PWM1_1, pwmChannelA, 1}, // [SD_B0_02]
	{PC13, PWM1_0, pwmChannelB, 1}, // [SD_B0_01]
	{PC12, PWM1_0, pwmChannelA, 1}, // [SD_B0_00]
	{PC17, PWM1_2, pwmChannelB, 1}, // [SD_B0_05]
	{PC16, PWM1_2, pwmChannelA, 1}, // [SD_B0_04]
	{PD22, PWM3_3, pwmChannelB, 1}, // [EMC_22]
	{PD29, PWM3_0, pwmChannelA, 1}, // [EMC_29]
}
