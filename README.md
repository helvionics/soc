# Helvionics SoC Packages (`go.helvionics.tech/soc`)

Out-of-tree TinyGo SoC support packages built on the opt-in `platformhooks` runtime contract.

## Packages

| Package | Description |
| :--- | :--- |
| `hal` | Chip-agnostic hardware interfaces (`Console`, `InputPin`, `BlockDevice`, `I2C`, `SPI`, `Watchdog`, `DeepSleep`, `ResetCause`). |
| `hal/console` | Chip-agnostic runtime console binder (`putchar`/`getchar`/`buffered`), `Null` console sink, and scheduler-aware yield helpers. |
| `hal/usb` | Generic USB device stack (descriptors, CDC, HID keyboard/mouse, MSC, MIDI) behind `usb.Controller`. |
| `cpuload` | CPU load of each core, split into goroutine groups, interrupts, garbage collection, lock contention, scheduler and idle (`-tags=cpuload`, ESP32 family). |
| `internal/ringbuf` | Shared lock-free RX ring buffer for SoC UART drivers. |
| `cpu/{cortexm,riscv,xtensa}` | CPU core support shared by the SoC packages: Cortex-M7 L1 caches, the RISC-V trap handler, and the Xtensa vector table. |
| `mcu/raspberrypi/rp2` | RP2040, RP2350A, and RP2350B drivers, `reg/`, `deepsleep/`, `watchdog/`, multicore (`scheduler.cores`), flash-safe, `soc.psram`, USB controller, and `-serial={usb,uart,none}` console. Targets: `target/raspberrypi/{rp2040,rp2350}`. |
| `mcu/espressif/esp32` | ESP32, S3, C3, C5, C6, H2, and P4 drivers, `reg/`, `deepsleep/`, `watchdog/`, multicore (`esp32`, `esp32s3`, `esp32p4`), ESP32-S3 USB-OTG and Octal PSRAM (`soc.psram`), and `-serial={usb,uart,none}` console. Targets: `target/espressif/<chip>`. |
| `mcu/nordic/nrf52` | Baremetal nRF52832, nRF52833, and nRF52840 drivers, `reg/`, 32.768 kHz RTC timer hooks, `deepsleep/`, `watchdog/`, nRF52840 USBD controller (`soc/hal/usb`), hardware RNG, and `-serial={usb,uart,none}` console. Targets: `target/nordic/{nrf52832,nrf52833,nrf52840}`. |
| `mcu/st/stm32` | Core STM32 subfamilies (`stm32f103`, `stm32f407`, `stm32g0b1`, `stm32h753`, `stm32l4x2`, `stm32wl5x_cm4`) drivers, `reg/`, clock & timer hooks, STM32F4/H7 USB OTG-FS (`soc/hal/usb`), `watchdog/`, WLx `deepsleep/`, hardware RNG, and `-serial={usb,uart,none}` console. Targets: `target/st/<chip>`. |
| `mcu/microchip/avr` | ATmega328P drivers, `reg/`, Timer0 monotonic clock & sleep hooks, UART/SPI/I2C/PWM/ADC, and `-serial={uart,none}` console. Targets: `target/microchip/atmega328p`. |
| `mcu/microchip/sam` | ATSAMD21 (Cortex-M0+) and ATSAMD51 (Cortex-M4) drivers, `reg/`, 32.768 kHz RTC timer hooks, `watchdog/`, USB device controller (`soc/hal/usb`), SAMD51 hardware RNG, and `-serial={usb,uart,none}` console. Targets: `target/microchip/{atsamd21g18a,atsamd51j19a}`. |
| `mcu/nxp/imxrt` | MIMXRT1062 (i.MX RT1062, Cortex-M7) drivers, `reg/`, SysTick/DWT/PIT timer hooks, LPUART/LPI2C/LPSPI/ADC/PWM, USB OTG device controller (`soc/hal/usb`), and `-serial={usb,uart,none}` console. Targets: `target/nxp/mimxrt1062`. |
| `mcu/broadcom/bcm` | Baremetal BCM2835/2836/2837 (ARM1176 / Cortex-A7 / Cortex-A53) drivers, `reg/` (VideoCore mailbox), 1 MHz system timer hooks, GPIO + firmware expander, PL011 and mini UART, and `-serial={uart,none}` console. Targets: `target/broadcom/{bcm2835,bcm2836,bcm2837}`. |

## Usage

SoC targets are inherited by board packages via `pkg:` target resolution:

```json
{
    "inherits": ["pkg:go.helvionics.tech/soc/target/raspberrypi/rp2350"],
    "boardpackage": "go.helvionics.tech/board/pimoroni/tiny-2350"
}
```

Requires a TinyGo compiler with `platformhooks` support ([github.com/helvionics/tinygo](https://github.com/helvionics/tinygo)).

## Build Tags

### TinyGo Runtime Tags
- `platformhooks`: Opts into the out-of-tree runtime hook contract.
- `platform.hwrng`: Routes `runtime.initRand()` and `crypto/rand.Reader` to `runtime.platformRand() (uint32, bool)`.
- `platform.cpuload`: Set by targets that support `cpuload`. Their `platformTicks` must return with interrupts masked.
- `platform.clic`: Routes `runtime/interrupt.In()` to `platformInterruptIn()` on RISC-V CLIC chips.
- `platform.cores.4` / `platform.cores.8`: Overrides `numCPU` (default `2`) under `-scheduler=cores`.
- `armv6m`: Set by ARMv6-M SoC targets (e.g. `rp2040`, `stm32g0b1`) for ARMv6-M hardfault handling.

### SoC & Board Tags
- `soc.<chip>`: Selects chip-specific registers and drivers (e.g., `soc.rp2040`, `soc.rp2350`, `soc.esp32s3`, `soc.esp32c3`, ...).
- `soc.psram`: Enables out-of-tree external PSRAM support (replaces in-tree `machine.psram`).
- `cpuload`: Measures CPU load (`-tags=cpuload`). The program must import `go.helvionics.tech/soc/cpuload`.
- `usbotg`: Enables full USB-OTG device mode on ESP32-S3 (`-tags=usbotg`).
- `serial.usb` / `serial.uart` / `serial.none`: Selected automatically via `-serial=`.

## Regenerating Register Definitions from SVDs

SVD and ATDF device descriptions are read directly from the sibling `tinygo/lib/` tree (`SVD_DIR ?= ../tinygo/lib`, no git submodules in this repository). See `svd/README.md` for upstream sources and regeneration instructions. To regenerate all `*/reg/*.go` register definitions and vector tables:

```bash
make gen-reg
```

Individual families can be regenerated with `make gen-reg-rp2`, `make gen-reg-esp32`, `make gen-reg-nrf52`, or `make gen-reg-stm32`. Override paths with `SVD_DIR=/path/to/svds` and `GEN_DEVICE_SVD=/path/to/gen-device-svd` (defaults to `../tinygo/lib` and `../tinygo/build/gen-device-svd`).
