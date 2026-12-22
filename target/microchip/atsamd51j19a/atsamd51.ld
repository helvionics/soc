
MEMORY
{
    /* A board sets the space its bootloader takes at the start of flash with
     * --defsym=_bootloader_size, 0 if it has none. */
    FLASH_TEXT (rw) : ORIGIN = 0x00000000+_bootloader_size, LENGTH = 0x00080000-_bootloader_size
    RAM (xrw)       : ORIGIN = 0x20000000, LENGTH = 0x00030000
}

_stack_size = 4K;

INCLUDE "targets/arm.ld"
