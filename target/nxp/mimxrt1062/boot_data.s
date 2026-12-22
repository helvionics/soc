// -----------------------------------------------------------------------------
//  file: boot_data.s
//  desc: image vector table and boot data read by the i.MX RT1062 boot ROM.
// -----------------------------------------------------------------------------
//  References
//    i.MX RT1060 Processor Reference Manual
//       - Section 9.7.1 "Image Vector Table and Boot Data"
//    Teensyduino 1.53 by Paul Stoffregen (PJRC)
//       - cores/teensy4/bootdata.c
//       - cores/teensy4/startup.c
// -----------------------------------------------------------------------------

.section .boot_data
.global  __boot_data
__boot_data:
    .word 0x60000000         // boot start location
    .word _image_size        // flash size
    .word 0                  // plugin flag, use 0 to indicate normal (non-plugin) ROM image

.section .ivt
.global  __ivt
__ivt:
    .word 0x402000D1         // header (version 4.0)
    .word _svectors          // image entry function
    .word 0                  // reserved
    .word 0                  // DCD info (optional, set to 0|NULL if unused)
    .word __boot_data        // boot data struct
    .word __ivt              // self
    .word 0                  // command sequence file (CSF) not provided in image
    .word 0                  // reserved
