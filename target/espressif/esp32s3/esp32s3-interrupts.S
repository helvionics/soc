// Xtensa interrupt and exception vectors for the ESP32-S3 (LX7 core).

.macro chip_literals
.Luser_exception_addr:
    .long   espradio_user_exception

    // Make espradio_user_exception a weak reference so programs that don't
    // link espradio (e.g. blinky) still build.  The default handler below
    // is used when no strong definition is provided.
    .weak   espradio_user_exception
.endm

.macro chip_load_rtc_store0 reg
    movi    \reg, 6
    slli    \reg, \reg, 28           // 0x60000000
    addmi   \reg, \reg, 0x4000       // 0x60004000
    addmi   \reg, \reg, 0x4000       // 0x60008000
    addi    \reg, \reg, 0x50         // 0x60008050
.endm

.macro chip_load_rtc_options0 reg
    addi    \reg, \reg, -0x50        // 0x60008000
.endm

// Write the cause to the RTC STORE registers for diagnosis, then reset.
.macro chip_double_exception
    // STORE0 = 0x55550000 + EXCCAUSE
    chip_load_rtc_store0 a0
    rsr     a1, EXCCAUSE
    movi    a2, 0x555
    slli    a2, a2, 20             // a2 = 0x55500000
    movi    a3, 5
    slli    a3, a3, 16             // a3 = 0x00050000
    or      a2, a2, a3             // a2 = 0x55550000
    or      a1, a2, a1             // a1 = 0x5555xxxx
    s32i    a1, a0, 0              // STORE0
    rsr     a1, DEPC
    s32i    a1, a0, 4              // STORE1 = DEPC
    rsr     a1, EPC1
    s32i    a1, a0, 8              // STORE2 = EPC1
    // Trigger software system reset (preserves RTC STORE regs).
    // Bit 31 of RTC_CNTL_OPTIONS0 is SW_SYS_RST.
    chip_load_rtc_options0 a0
    l32i    a1, a0, 0
    movi    a2, 1
    slli    a2, a2, 31
    or      a1, a1, a2
    s32i    a1, a0, 0              // trigger reset
1:  j       1b                     // wait for reset
.endm

.macro chip_exception
    // Call the C exception handler: espradio_user_exception(cause, epc, excvaddr, frame)
    // Using callx4 (same convention as handleInterrupt).
    mov     a6, a2              // a6 = EXCCAUSE (will be a2 after window rotate)
    l32i    a7, a1, 68          // a7 = EPC1 (saved earlier)
    rsr     a8, EXCVADDR        // a8 = faulting address
    mov     a9, a1              // a9 = frame pointer (callee a5)
    mov     a5, a1              // callee stack
    l32r    a2, .Luser_exception_addr
    callx4  a2
    // Does not return — loops forever in the C handler.
.endm

.macro chip_exception_text
.endm

#include "../../../cpu/xtensa/vectors.S"

// -----------------------------------------------------------------------
// Default weak espradio_user_exception, overridden by espradio's isr.c.
// In flash because an overflowed stack can reach .iram on the data bus (TRM 4.3.2).
// -----------------------------------------------------------------------
    .section .text.espradio_user_exception, "ax"
    .balign 4
.LhandleException_addr:
    .long   handleException
    .weak   espradio_user_exception
    .type   espradio_user_exception, @function
espradio_user_exception:
    entry   a1, 32
    mov     a10, a2
    mov     a11, a3
    mov     a12, a4
    l32r    a8, .LhandleException_addr
    callx8  a8
1:  waiti   0
    j       1b
    .size   espradio_user_exception, . - espradio_user_exception
