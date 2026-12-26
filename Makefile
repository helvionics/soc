TINYGO_DIR ?= ../tinygo
SVD_DIR ?= $(TINYGO_DIR)/lib
GEN_DEVICE_SVD ?= $(TINYGO_DIR)/build/gen-device-svd
GEN_SCRIPT := ./svd/gen-reg.sh

.PHONY: gen-reg gen-reg-rp2 gen-reg-esp32 gen-reg-nrf52 gen-reg-stm32

gen-reg: gen-reg-rp2 gen-reg-esp32 gen-reg-nrf52 gen-reg-stm32

$(GEN_DEVICE_SVD):
	cd $(TINYGO_DIR) && GOWORK=off go build -o build/gen-device-svd ./tools/gen-device-svd/

gen-reg-rp2: $(GEN_DEVICE_SVD)
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/cmsis-svd/cmsis-svd-data/tree/main/data/RaspberryPi "" $(SVD_DIR)/cmsis-svd/data/RaspberryPi/rp2040.svd rp soc.rp2040 mcu/raspberrypi/rp2/reg target/raspberrypi/rp2040
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/cmsis-svd/cmsis-svd-data/tree/main/data/RaspberryPi "" $(SVD_DIR)/cmsis-svd/data/RaspberryPi/rp2350.svd rp soc.rp2350 mcu/raspberrypi/rp2/reg target/raspberrypi/rp2350

gen-reg-esp32: $(GEN_DEVICE_SVD)
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/esp32-svd software $(SVD_DIR)/esp32-svd/svd/esp32.svd   esp soc.esp32   mcu/espressif/esp32/reg
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/esp32-svd software $(SVD_DIR)/esp32-svd/svd/esp32s3.svd esp soc.esp32s3 mcu/espressif/esp32/reg
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/esp32-svd software $(SVD_DIR)/esp32-svd/svd/esp32c3.svd esp soc.esp32c3 mcu/espressif/esp32/reg
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/esp32-svd software $(SVD_DIR)/esp32-svd/svd/esp32c5.svd esp soc.esp32c5 mcu/espressif/esp32/reg
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/esp32-svd software $(SVD_DIR)/esp32-svd/svd/esp32c6.svd esp soc.esp32c6 mcu/espressif/esp32/reg
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/esp32-svd software $(SVD_DIR)/esp32-svd/svd/esp32h2.svd esp soc.esp32h2 mcu/espressif/esp32/reg
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/esp32-svd software $(SVD_DIR)/esp32-svd/svd/esp32p4.svd esp soc.esp32p4 mcu/espressif/esp32/reg

gen-reg-nrf52: $(GEN_DEVICE_SVD)
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/NordicSemiconductor/nrfx/tree/master/mdk "" $(SVD_DIR)/nrfx/mdk/nrf52.svd    nrf soc.nrf52832 mcu/nordic/nrf52/reg target/nordic/nrf52832
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/NordicSemiconductor/nrfx/tree/master/mdk "" $(SVD_DIR)/nrfx/mdk/nrf52833.svd nrf soc.nrf52833 mcu/nordic/nrf52/reg target/nordic/nrf52833
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/NordicSemiconductor/nrfx/tree/master/mdk "" $(SVD_DIR)/nrfx/mdk/nrf52840.svd nrf soc.nrf52840 mcu/nordic/nrf52/reg target/nordic/nrf52840

gen-reg-stm32: $(GEN_DEVICE_SVD)
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/stm32-svd "" $(SVD_DIR)/stm32-svd/svd/stm32f103.svd     stm32 soc.stm32f103     mcu/st/stm32/reg target/st/stm32f103
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/stm32-svd "" $(SVD_DIR)/stm32-svd/svd/stm32f407.svd     stm32 soc.stm32f407     mcu/st/stm32/reg target/st/stm32f407
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/stm32-svd "" $(SVD_DIR)/stm32-svd/svd/stm32g0b1.svd     stm32 soc.stm32g0b1     mcu/st/stm32/reg target/st/stm32g0b1
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/stm32-svd "" $(SVD_DIR)/stm32-svd/svd/stm32h753.svd     stm32 soc.stm32h753     mcu/st/stm32/reg target/st/stm32h753
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/stm32-svd "" $(SVD_DIR)/stm32-svd/svd/stm32l4x2.svd     stm32 soc.stm32l4x2     mcu/st/stm32/reg target/st/stm32l4x2
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/stm32-svd "" $(SVD_DIR)/stm32-svd/svd/stm32wl5x_cm4.svd stm32 soc.stm32wl5x_cm4 mcu/st/stm32/reg target/st/stm32wl5x_cm4
