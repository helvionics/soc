# Helvionics SoC Packages (`github.com/helvionics/soc`)

Out-of-tree TinyGo SoC support packages built on the opt-in `platformhooks` runtime contract.

## Packages

| Package | Description |
| :--- | :--- |
| `hal` | Chip-agnostic hardware interfaces (`Console`, `InputPin`, `BlockDevice`, `I2C`, `SPI`, `Watchdog`, `DeepSleep`, `ResetCause`). |
| `usb` | Generic USB device stack (descriptors, CDC, HID keyboard/mouse, MSC, MIDI) behind `usb.Controller`. |
| `rp2` | RP2040, RP2350A, and RP2350B drivers, SVD registers (`rp2/reg`), deep sleep (`rp2/deepsleep`), multicore (`scheduler.cores`), flash-safe, `soc.psram`, USB controller, and `-serial={usb,uart,none}` console. Targets: `rp2/rp2040`, `rp2/rp2350`. |
| `esp32` | ESP32, ESP32-S3, ESP32-C3, ESP32-C5, ESP32-C6, ESP32-H2, and ESP32-P4 drivers, SVD registers (`esp32/reg`), deep sleep (`esp32/deepsleep`), watchdog (`esp32/watchdog`), multicore (`esp32`, `esp32s3`, `esp32p4`), ESP32-S3 USB-OTG and Octal PSRAM (`soc.psram`), and `-serial={usb,uart,none}` console. Targets: `esp32/<chip>`. |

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
