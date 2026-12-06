// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

//go:build linux

#include "textflag.h"
#include "go_asm.h"

#define SYS_futex 202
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

// futex calls futex(DI, SI, DX, NULL) and traps on an error other than
// EAGAIN and EINTR, which the callers answer by reading the word again.
TEXT handofftest_futex(SB), NOSPLIT|NOFRAME, $0
	MOVQ $0, R10
	MOVL $SYS_futex, AX
	SYSCALL
	CMPQ AX, $0
	JGE  ok
	CMPQ AX, $-EAGAIN
	JEQ  ok
	CMPQ AX, $-EINTR
	JEQ  ok
	INT  $3

ok:
	RET

// request puts the request AX in the slot, wakes the worker and waits until
// the worker has run it.
TEXT handofftest_request(SB), NOSPLIT|NOFRAME, $0
	MOVL  $0, ·theSlot+slot_done(SB)
	XCHGL AX, ·theSlot+slot_request(SB)
	LEAQ  ·theSlot+slot_request(SB), DI
	MOVL  $FUTEX_WAKE_PRIVATE, SI
	MOVL  $1, DX
	CALL  handofftest_futex(SB)

wait:
	MOVL ·theSlot+slot_done(SB), AX
	CMPL AX, $0
	JNE  done
	LEAQ ·theSlot+slot_done(SB), DI
	MOVL $FUTEX_WAIT_PRIVATE, SI
	MOVL $0, DX
	CALL handofftest_futex(SB)
	JMP  wait

done:
	XORL AX, AX
	RET

// void callbackHandoff(void *fn, void *frame, int n, uintptr_t ctxt)
TEXT handofftest_callbackHandoff(SB), NOSPLIT|NOFRAME, $0
	// The stack pointer before the call is the return address slot plus 8.
	LEAQ 8(SP), AX
	ANDQ $15, AX
	ORQ  AX, ·theSlot+slot_callbackMisalign(SB)
	INCQ ·theSlot+slot_callbacks(SB)
	MOVQ DI, ·theSlot+slot_callbackFn(SB)
	MOVQ SI, ·theSlot+slot_callbackFrame(SB)
	MOVL DX, AX                                // n is a 32-bit int
	MOVQ AX, ·theSlot+slot_callbackN(SB)
	MOVQ CX, ·theSlot+slot_callbackCtxt(SB)
	MOVQ DI, ·theSlot+slot_fn(SB)
	MOVQ SI, ·theSlot+slot_frame(SB)
	MOVQ CX, ·theSlot+slot_ctxt(SB)
	MOVL $const_requestCallback, AX
	JMP  handofftest_request(SB)

// int callHandoff(void *block)
TEXT handofftest_callHandoff(SB), NOSPLIT|NOFRAME, $0
	INCQ ·theSlot+slot_calls(SB)
	MOVQ DI, ·theSlot+slot_callBlock(SB)
	MOVQ DI, ·theSlot+slot_block(SB)
	MOVL $const_requestCall, AX
	JMP  handofftest_request(SB)

// void workerLoop(void)
TEXT handofftest_workerLoop(SB), NOSPLIT|NOFRAME, $0
	PUSHQ BP // aligns the stack pointer to 16 bytes for the calls

loop:
	MOVL ·theSlot+slot_request(SB), AX
	CMPL AX, $const_requestNone
	JNE  take
	LEAQ ·theSlot+slot_request(SB), DI
	MOVL $FUTEX_WAIT_PRIVATE, SI
	MOVL $const_requestNone, DX
	CALL handofftest_futex(SB)
	JMP  loop

take:
	MOVL $const_requestNone, ·theSlot+slot_request(SB)
	CMPL AX, $const_requestStop
	JEQ  stop
	CMPL AX, $const_requestCall
	JEQ  call
	MOVQ ·theSlot+slot_fn(SB), DI
	MOVQ ·theSlot+slot_frame(SB), SI
	MOVL $0, DX
	MOVQ ·theSlot+slot_ctxt(SB), CX
	MOVQ ·theSlot+slot_crosscall2(SB), AX
	CALL AX                               // crosscall2(fn, frame, 0, ctxt)
	JMP  finished

call:
	MOVQ ·theSlot+slot_block(SB), DI
	MOVQ ·theSlot+slot_syscallX(SB), AX
	CALL AX                              // syscallX(block)

finished:
	MOVL  $1, AX
	XCHGL AX, ·theSlot+slot_done(SB)
	LEAQ  ·theSlot+slot_done(SB), DI
	MOVL  $FUTEX_WAKE_PRIVATE, SI
	MOVL  $1, DX
	CALL  handofftest_futex(SB)
	JMP   loop

stop:
	POPQ BP
	RET

// void stopWorker(void)
TEXT handofftest_stopWorker(SB), NOSPLIT|NOFRAME, $0
	MOVL  $const_requestStop, AX
	XCHGL AX, ·theSlot+slot_request(SB)
	LEAQ  ·theSlot+slot_request(SB), DI
	MOVL  $FUTEX_WAKE_PRIVATE, SI
	MOVL  $1, DX
	CALL  handofftest_futex(SB)
	XORL  AX, AX
	RET

// struct { int64_t a, b, c; } triple(int64_t a, int64_t b, int64_t c)
// returns its result in the memory that DI points to.
TEXT handofftest_triple(SB), NOSPLIT|NOFRAME, $0
	MOVQ SI, 0(DI)
	MOVQ DX, 8(DI)
	MOVQ CX, 16(DI)
	MOVQ DI, AX
	RET
