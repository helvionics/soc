# Register Generation from SVD and ATDF Files

`embedded/soc` does not duplicate SVD or ATDF files or carry Git submodules.
Register generation reads the device descriptions directly from the sibling
`embedded/tinygo/lib/` tree (`SVD_DIR ?= ../tinygo/lib`), which `copybara`
keeps in sync with upstream TinyGo.

## Upstream Sources

| Family | TinyGo Path (`embedded/tinygo/lib/`) | Upstream Repository |
| :--- | :--- | :--- |
| Raspberry Pi RP2, Microchip SAM, NXP i.MX RT | `cmsis-svd/data/` | `https://github.com/cmsis-svd/cmsis-svd-data` |
| Espressif ESP32, S3, C3, C5, C6, H2, P4 | `esp32-svd/svd/` | `https://github.com/tinygo-org/esp32-svd` |
| Nordic nRF52 (and nRF53/nRF54) | `nrfx/mdk/` | `https://github.com/NordicSemiconductor/nrfx` (`mdk/`) |
| STMicroelectronics STM32 | `stm32-svd/svd/` | `https://github.com/tinygo-org/stm32-svd` |
| Microchip AVR (ATDF packs) | `avr/packs/` | `http://packs.download.atmel.com/` / TinyGo `lib/avr` |

For silicon families not covered by upstream TinyGo (for example TI Sitara
AM263Px), vendor only the needed chip SVD under `svd/<vendor>/` and pass its
path to `gen-reg.sh`.

## Regenerating Registers in Depot

1. Build the device generator via `blz`:
   ```bash
   blz build //embedded/tinygo:gen-device-svd
   ```
   For AVR `.atdf` files, build `blz build //embedded/tinygo:gen-device-avr`.
2. Run `embedded/soc/svd/gen-reg.sh` from `embedded/soc/` pointing at the SVD
   file under `../tinygo/lib/`:
   ```bash
   ./svd/gen-reg.sh ../../.build/default/embedded/tinygo/gen-device-svd \
     <source-url> "<interrupts>" ../tinygo/lib/<rel-path> \
     <gen-pkg> <build-tag> <out-go-dir> [out-s-dir]
   ```
   See `embedded/soc/Makefile` for the exact per-family arguments.
3. Never hand-edit generated `reg` files; put manual helpers or bitfield
   aliases in separate companion files.
