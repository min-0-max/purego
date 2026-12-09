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
// returns to the caller of countCall with the block untouched in R0. R9 and
// R10 are temporary registers of the C calling convention.
TEXT handofftest_countCall(SB), NOSPLIT|NOFRAME, $0
	MOVD $·theCounts(SB), R9
	MOVD countSlot_calls(R9), R10
	ADD  $1, R10
	MOVD R10, countSlot_calls(R9)
	MOVD countSlot_syscallX(R9), R9
	JMP  (R9)

// void countCallback(void *fn, void *frame, int n, uintptr_t ctxt) counts the
// callback and jumps to crosscall2 with the arguments untouched in R0 to R3.
TEXT handofftest_countCallback(SB), NOSPLIT|NOFRAME, $0
	MOVD $·theCounts(SB), R9
	MOVD countSlot_callbacks(R9), R10
	ADD  $1, R10
	MOVD R10, countSlot_callbacks(R9)
	MOVD countSlot_crosscall2(R9), R9
	JMP  (R9)
