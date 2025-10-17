#include "textflag.h"

TEXT ·Bump(SB), $8-8
    MOVQ $0, BP
    MOVQ $1000000, CX

loop:
    INCQ BP          // BP++
    DECQ CX          // CX--
    JNZ  loop        // continue until CX == 0

    MOVQ BP, ret+0(FP)
    RET
