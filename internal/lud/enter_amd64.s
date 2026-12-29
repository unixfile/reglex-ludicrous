#include "textflag.h"

// func enter(fn uintptr, c *call, sp uintptr) int32
// It runs fn on the stack at sp. C keeps R12, R14 and BP.
TEXT ·enter(SB), NOSPLIT, $0-28
	MOVQ fn+0(FP), CX
	MOVQ c+8(FP), DI
	MOVQ sp+16(FP), AX
	MOVQ SP, R12
	MOVQ AX, SP
	CALL CX
	MOVQ R12, SP
	MOVL AX, ret+24(FP)
	RET
