TINYGO_DIR ?= ../tinygo
GEN_DEVICE_SVD ?= $(TINYGO_DIR)/build/gen-device-svd
GEN_SCRIPT := ./scripts/gen-reg.sh

.PHONY: gen-reg gen-reg-rp2 gen-reg-esp32 gen-reg-nrf52 gen-reg-stm32

gen-reg: gen-reg-rp2 gen-reg-esp32 gen-reg-nrf52 gen-reg-stm32

$(GEN_DEVICE_SVD):
	cd $(TINYGO_DIR) && GOWORK=off go build -o build/gen-device-svd ./tools/gen-device-svd/

gen-reg-rp2: $(GEN_DEVICE_SVD)
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/cmsis-svd/cmsis-svd-data/tree/main/data/RaspberryPi "" svd/cmsis-svd/data/RaspberryPi/rp2040.svd rp soc.rp2040 rp2/reg rp2/rp2040
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/cmsis-svd/cmsis-svd-data/tree/main/data/RaspberryPi "" svd/cmsis-svd/data/RaspberryPi/rp2350.svd rp soc.rp2350 rp2/reg rp2/rp2350

gen-reg-esp32: $(GEN_DEVICE_SVD)
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/esp32-svd software svd/esp32-svd/svd/esp32.svd   reg soc.esp32   esp32/reg
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/esp32-svd software svd/esp32-svd/svd/esp32s3.svd reg soc.esp32s3 esp32/reg
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/esp32-svd software svd/esp32-svd/svd/esp32c3.svd reg soc.esp32c3 esp32/reg
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/esp32-svd software svd/esp32-svd/svd/esp32c5.svd reg soc.esp32c5 esp32/reg
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/esp32-svd software svd/esp32-svd/svd/esp32c6.svd reg soc.esp32c6 esp32/reg
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/esp32-svd software svd/esp32-svd/svd/esp32h2.svd reg soc.esp32h2 esp32/reg
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/esp32-svd software svd/esp32-svd/svd/esp32p4.svd reg soc.esp32p4 esp32/reg

gen-reg-nrf52: $(GEN_DEVICE_SVD)
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/NordicSemiconductor/nrfx/tree/master/mdk "" svd/nrfx/mdk/nrf52.svd    reg soc.nrf52832 nrf52/reg nrf52/nrf52832
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/NordicSemiconductor/nrfx/tree/master/mdk "" svd/nrfx/mdk/nrf52833.svd reg soc.nrf52833 nrf52/reg nrf52/nrf52833
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/NordicSemiconductor/nrfx/tree/master/mdk "" svd/nrfx/mdk/nrf52840.svd reg soc.nrf52840 nrf52/reg nrf52/nrf52840

gen-reg-stm32: $(GEN_DEVICE_SVD)
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/stm32-svd "" svd/stm32-svd/svd/stm32f103.svd     reg soc.stm32f103     stm32/reg stm32/stm32f103
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/stm32-svd "" svd/stm32-svd/svd/stm32f407.svd     reg soc.stm32f407     stm32/reg stm32/stm32f407
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/stm32-svd "" svd/stm32-svd/svd/stm32g0b1.svd     reg soc.stm32g0b1     stm32/reg stm32/stm32g0b1
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/stm32-svd "" svd/stm32-svd/svd/stm32h753.svd     reg soc.stm32h753     stm32/reg stm32/stm32h753
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/stm32-svd "" svd/stm32-svd/svd/stm32l4x2.svd     reg soc.stm32l4x2     stm32/reg stm32/stm32l4x2
	$(GEN_SCRIPT) $(GEN_DEVICE_SVD) https://github.com/tinygo-org/stm32-svd "" svd/stm32-svd/svd/stm32wl5x_cm4.svd reg soc.stm32wl5x_cm4 stm32/reg stm32/stm32wl5x_cm4
