// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

//go:build darwin || linux

#include "textflag.h"
#include "go_asm.h"

GLOBL ·countCallABI0(SB), NOPTR|RODATA, $8
DATA ·countCallABI0(SB)/8, $handofftest_countCall(SB)
GLOBL ·countCallbackABI0(SB), NOPTR|RODATA, $8
DATA ·countCallbackABI0(SB)/8, $handofftest_countCallback(SB)

// int countCall(void *block) counts the call and jumps to syscallX, which
// returns to the caller of countCall with the block untouched in DI.
TEXT handofftest_countCall(SB), NOSPLIT|NOFRAME, $0
	INCQ ·theCounts+countSlot_calls(SB)
	MOVQ ·theCounts+countSlot_syscallX(SB), AX
	JMP  AX

// void countCallback(void *fn, void *frame, int n, uintptr_t ctxt) counts the
// callback and jumps to crosscall2 with the arguments untouched in DI, SI, DX
// and CX.
TEXT handofftest_countCallback(SB), NOSPLIT|NOFRAME, $0
	INCQ ·theCounts+countSlot_callbacks(SB)
	MOVQ ·theCounts+countSlot_crosscall2(SB), AX
	JMP  AX
