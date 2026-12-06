// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

//go:build linux

#include "textflag.h"
#include "go_asm.h"

#define SYS_futex 98
#define FUTEX_WAIT_PRIVATE 128
#define FUTEX_WAKE_PRIVATE 129
#define EAGAIN 11
#define EINTR 4

GLOBL ·callbackHandoffABI0(SB), NOPTR|RODATA, $8
DATA ·callbackHandoffABI0(SB)/8, $handofftest_callbackHandoff(SB)
GLOBL ·callHandoffABI0(SB), NOPTR|RODATA, $8
DATA ·callHandoffABI0(SB)/8, $handofftest_callHandoff(SB)
GLOBL ·workerLoopABI0(SB), NOPTR|RODATA, $8
DATA ·workerLoopABI0(SB)/8, $handofftest_workerLoop(SB)
GLOBL ·stopWorkerABI0(SB), NOPTR|RODATA, $8
DATA ·stopWorkerABI0(SB)/8, $handofftest_stopWorker(SB)
GLOBL ·tripleABI0(SB), NOPTR|RODATA, $8
DATA ·tripleABI0(SB)/8, $handofftest_triple(SB)

// The C ABI functions below save R27, which the Go assembler uses to address
// a variable and which C requires to be preserved, and R30, the link register.

// futex calls futex(R0, R1, R2, NULL) and traps on an error other than
// EAGAIN and EINTR, which the callers answer by reading the word again.
TEXT handofftest_futex(SB), NOSPLIT|NOFRAME, $0
	MOVD $0, R3
	MOVD $SYS_futex, R8
	SVC
	TBZ  $63, R0, ok
	CMN  $EAGAIN, R0
	BEQ  ok
	CMN  $EINTR, R0
	BEQ  ok
	BRK

ok:
	RET

// request puts the request R10 in the slot, wakes the worker and waits until
// the worker has run it.
TEXT handofftest_request(SB), NOSPLIT|NOFRAME, $0
	SUB   $16, RSP
	MOVD  R30, 0(RSP)
	MOVD  $·theSlot+slot_done(SB), R9
	MOVW  $0, R11
	STLRW R11, (R9)
	MOVD  $·theSlot+slot_request(SB), R0
	STLRW R10, (R0)
	MOVD  $FUTEX_WAKE_PRIVATE, R1
	MOVD  $1, R2
	BL    handofftest_futex(SB)

wait:
	MOVD  $·theSlot+slot_done(SB), R0
	LDARW (R0), R9
	CBNZW R9, done
	MOVD  $FUTEX_WAIT_PRIVATE, R1
	MOVD  $0, R2
	BL    handofftest_futex(SB)
	B     wait

done:
	MOVD 0(RSP), R30
	ADD  $16, RSP
	MOVD $0, R0
	RET

// void callbackHandoff(void *fn, void *frame, int n, uintptr_t ctxt)
TEXT handofftest_callbackHandoff(SB), NOSPLIT|NOFRAME, $0
	MOVD RSP, R9
	SUB  $16, RSP
	STP  (R27, R30), 0(RSP)
	AND  $15, R9
	MOVD ·theSlot+slot_callbackMisalign(SB), R10
	ORR  R9, R10
	MOVD R10, ·theSlot+slot_callbackMisalign(SB)
	MOVD ·theSlot+slot_callbacks(SB), R10
	ADD  $1, R10
	MOVD R10, ·theSlot+slot_callbacks(SB)
	MOVD R0, ·theSlot+slot_callbackFn(SB)
	MOVD R1, ·theSlot+slot_callbackFrame(SB)
	MOVWU R2, R10                              // n is a 32-bit int
	MOVD R10, ·theSlot+slot_callbackN(SB)
	MOVD R3, ·theSlot+slot_callbackCtxt(SB)
	MOVD R0, ·theSlot+slot_fn(SB)
	MOVD R1, ·theSlot+slot_frame(SB)
	MOVD R3, ·theSlot+slot_ctxt(SB)
	MOVD $const_requestCallback, R10
	BL   handofftest_request(SB)
	LDP  0(RSP), (R27, R30)
	ADD  $16, RSP
	RET

// int callHandoff(void *block)
TEXT handofftest_callHandoff(SB), NOSPLIT|NOFRAME, $0
	SUB  $16, RSP
	STP  (R27, R30), 0(RSP)
	MOVD ·theSlot+slot_calls(SB), R10
	ADD  $1, R10
	MOVD R10, ·theSlot+slot_calls(SB)
	MOVD R0, ·theSlot+slot_callBlock(SB)
	MOVD R0, ·theSlot+slot_block(SB)
	MOVD $const_requestCall, R10
	BL   handofftest_request(SB)
	LDP  0(RSP), (R27, R30)
	ADD  $16, RSP
	RET

// void workerLoop(void)
TEXT handofftest_workerLoop(SB), NOSPLIT|NOFRAME, $0
	SUB $16, RSP
	STP (R27, R30), 0(RSP)

loop:
	MOVD  $·theSlot+slot_request(SB), R0
	LDARW (R0), R10
	CBNZW R10, take
	MOVD  $FUTEX_WAIT_PRIVATE, R1
	MOVD  $const_requestNone, R2
	BL    handofftest_futex(SB)
	B     loop

take:
	MOVW  $const_requestNone, R11
	STLRW R11, (R0)
	CMPW  $const_requestStop, R10
	BEQ   stop
	CMPW  $const_requestCall, R10
	BEQ   call
	MOVD  ·theSlot+slot_fn(SB), R0
	MOVD  ·theSlot+slot_frame(SB), R1
	MOVD  $0, R2
	MOVD  ·theSlot+slot_ctxt(SB), R3
	MOVD  ·theSlot+slot_crosscall2(SB), R9
	BL    (R9)                            // crosscall2(fn, frame, 0, ctxt)
	B     finished

call:
	MOVD ·theSlot+slot_block(SB), R0
	MOVD ·theSlot+slot_syscallX(SB), R9
	BL   (R9)                            // syscallX(block)

finished:
	MOVD  $·theSlot+slot_done(SB), R0
	MOVW  $1, R9
	STLRW R9, (R0)
	MOVD  $FUTEX_WAKE_PRIVATE, R1
	MOVD  $1, R2
	BL    handofftest_futex(SB)
	B     loop

stop:
	LDP 0(RSP), (R27, R30)
	ADD $16, RSP
	RET

// void stopWorker(void)
TEXT handofftest_stopWorker(SB), NOSPLIT|NOFRAME, $0
	SUB   $16, RSP
	STP   (R27, R30), 0(RSP)
	MOVD  $·theSlot+slot_request(SB), R0
	MOVW  $const_requestStop, R9
	STLRW R9, (R0)
	MOVD  $FUTEX_WAKE_PRIVATE, R1
	MOVD  $1, R2
	BL    handofftest_futex(SB)
	LDP   0(RSP), (R27, R30)
	ADD   $16, RSP
	MOVD  $0, R0
	RET

// struct { int64_t a, b, c; } triple(int64_t a, int64_t b, int64_t c)
// returns its result in the memory that R8 points to.
TEXT handofftest_triple(SB), NOSPLIT|NOFRAME, $0
	MOVD R0, 0(R8)
	MOVD R1, 8(R8)
	MOVD R2, 16(R8)
	RET
