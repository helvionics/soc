# Helvionics SoC Packages (`github.com/helvionics/soc`)

Out-of-tree TinyGo SoC support packages built on the opt-in `platformhooks` runtime contract.

## Packages

| Package | Description |
| :--- | :--- |
| `hal` | Chip-agnostic hardware interfaces (`Console`, `InputPin`, `BlockDevice`, `I2C`, `SPI`, `Watchdog`, `DeepSleep`, `ResetCause`). |
| `usb` | Generic USB device stack (descriptors, CDC, HID keyboard/mouse, MSC, MIDI) behind `usb.Controller`. |
| `rp2` | RP2040, RP2350A, and RP2350B drivers, SVD registers (`rp2/reg`), deep sleep (`rp2/deepsleep`), multicore (`scheduler.cores`), flash-safe, `soc.psram`, USB controller, and `-serial={usb,uart,none}` console. Targets: `rp2/rp2040`, `rp2/rp2350`. |
| `esp32` | ESP32, ESP32-S3, ESP32-C3, ESP32-C5, ESP32-C6, ESP32-H2, and ESP32-P4 drivers, SVD registers (`esp32/reg`), deep sleep (`esp32/deepsleep`), watchdog (`esp32/watchdog`), multicore (`esp32`, `esp32s3`, `esp32p4`), ESP32-S3 USB-OTG and Octal PSRAM (`soc.psram`), and `-serial={usb,uart,none}` console. Targets: `esp32/<chip>`. |
| `nrf52` | Baremetal nRF52832, nRF52833, and nRF52840 drivers, SVD registers (`nrf52/reg`), 32.768 kHz RTC timer hooks, deep sleep (`nrf52/deepsleep`), watchdog (`nrf52/watchdog`), nRF52840 USBD controller (`soc/usb`), hardware RNG, and `-serial={usb,uart,none}` console. Targets: `nrf52/{nrf52832,nrf52833,nrf52840}`. |
| `stm32` | Core STM32 subfamilies (`stm32f103`, `stm32f407`, `stm32g0b1`, `stm32h753`, `stm32l4x2`, `stm32wl5x_cm4`) drivers, SVD registers (`stm32/reg`), clock & timer hooks, STM32F4/H7 USB OTG-FS (`soc/usb`), watchdog (`stm32/watchdog`), WLx deep sleep (`stm32/deepsleep`), hardware RNG, and `-serial={usb,uart,none}` console. Targets: `stm32/<chip>`. |

## Usage

SoC targets are inherited by board packages via `pkg:` target resolution:

```json
{
    "inherits": ["pkg:github.com/helvionics/soc/rp2/rp2350"],
    "build-tags": ["soc.defaultplatform"],
    "boardpackage": "github.com/helvionics/board/pimoroni/tiny-2350"
}
```

Requires a TinyGo compiler with `platformhooks` support ([github.com/helvionics/tinygo](https://github.com/helvionics/tinygo)).

## Build Tags

### TinyGo Runtime Tags
- `platformhooks`: Opts into the out-of-tree runtime hook contract.
- `platform.hwrng`: Routes `runtime.initRand()` and `crypto/rand.Reader` to `runtime.platformRand() (uint32, bool)`.
- `platform.clic`: Routes `runtime/interrupt.In()` to `platformInterruptIn()` on RISC-V CLIC chips.
- `platform.cores.4` / `platform.cores.8`: Overrides `numCPU` (default `2`) under `-scheduler=cores`.
- `armv6m`: Set by `cortex-m0`/`cortex-m0plus` base targets for ARMv6-M hardfault handling.

### SoC & Board Tags
- `soc.<chip>`: Selects chip-specific registers and drivers (e.g., `soc.rp2040`, `soc.rp2350`, `soc.esp32s3`, `soc.esp32c3`, ...).
- `soc.defaultplatform`: Uses the SoC's default `platformInit0`/`platformInit1` calling `boardInit0`/`boardInit1`.
- `soc.psram`: Enables out-of-tree external PSRAM support (replaces in-tree `machine.psram`).
- `usbotg`: Enables full USB-OTG device mode on ESP32-S3 (`-tags=usbotg`).
- `serial.usb` / `serial.uart` / `serial.none`: Selected automatically via `-serial=`.

## Regenerating Register Definitions from SVDs

Upstream SVD repositories are pinned as git submodules under `svd/` (`cmsis-svd`, `esp32-svd`, `nrfx`, `stm32-svd`). To regenerate all `*/reg/*.go` register definitions and vector tables:

```bash
git submodule update --init
make gen-reg
```

Individual families can be regenerated with `make gen-reg-rp2`, `make gen-reg-esp32`, `make gen-reg-nrf52`, or `make gen-reg-stm32`. Override the generator path with `GEN_DEVICE_SVD=/path/to/gen-device-svd` (defaults to `../tinygo/build/gen-device-svd`).
