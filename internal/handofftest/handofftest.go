// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

//go:build linux && (amd64 || arm64)

// Package handofftest holds C ABI functions in assembly for the tests of
// purego.SetHandoff. A worker thread waits in WorkerLoop; the call handoff and
// the callback handoff put each call block or callback in one slot, wake the
// worker with a futex and wait on a futex until the worker has run it with
// syscallX or crosscall2. The handoffs record what they receive.
package handofftest

import "sync/atomic"

const (
	requestNone     = 0
	requestCallback = 1
	requestCall     = 2
	requestStop     = 3
)

// slot is the state that the assembly shares between the handoffs and the
// worker. The futex words request and done each have one waiter: the worker
// waits on request, and the thread of a handoff waits on done.
type slot struct {
	request uint32
	done    uint32

	// The arguments of the request.
	fn, frame, ctxt, block uintptr

	// The functions that the worker calls.
	syscallX, crosscall2 uintptr

	// The records of the handoffs.
	callbacks        uint64  // the number of callbacks
	callbackFn       uintptr // fn of the last callback
	callbackFrame    uintptr // frame of the last callback
	callbackN        uint64  // n of the last callback
	callbackCtxt     uintptr // ctxt of the last callback
	callbackMisalign uint64  // the bitwise or of the stack pointer modulo 16 at each callback
	calls            uint64  // the number of calls
	callBlock        uintptr // the block of the last call
}

var theSlot slot

// The addresses of the C ABI functions in handofftest_GOARCH.s.
var (
	callbackHandoffABI0 uintptr
	callHandoffABI0     uintptr
	workerLoopABI0      uintptr
	stopWorkerABI0      uintptr
	tripleABI0          uintptr
)

// Setup stores the addresses of syscallX and crosscall2, which the worker
// calls. It is called before the worker starts.
func Setup(syscallX, crosscall2 uintptr) {
	theSlot.syscallX = syscallX
	theSlot.crosscall2 = crosscall2
}

// CallbackHandoff returns the address of the C function
// void callbackHandoff(void *fn, void *frame, int n, uintptr_t ctxt), which
// records its arguments and the alignment of its stack pointer and hands the
// callback to the worker.
func CallbackHandoff() uintptr { return callbackHandoffABI0 }

// CallHandoff returns the address of the C function
// int callHandoff(void *block), which records the block and hands the call to
// the worker.
func CallHandoff() uintptr { return callHandoffABI0 }

// WorkerLoop returns the address of the C function void workerLoop(void),
// which runs each request of the handoffs on the calling thread until
// StopWorker is called.
func WorkerLoop() uintptr { return workerLoopABI0 }

// StopWorker returns the address of the C function void stopWorker(void),
// which ends WorkerLoop.
func StopWorker() uintptr { return stopWorkerABI0 }

// Triple returns the address of the C function
// struct { int64_t a, b, c; } triple(int64_t a, int64_t b, int64_t c),
// whose result is returned in memory.
func Triple() uintptr { return tripleABI0 }

// Record is a copy of what the handoffs received.
type Record struct {
	Callbacks        uint64
	CallbackFn       uintptr
	CallbackFrame    uintptr
	CallbackN        uint64
	CallbackCtxt     uintptr
	CallbackMisalign uint64
	Calls            uint64
	CallBlock        uintptr
}

// Read returns the records of the handoffs. It is called while no handoff
// runs.
func Read() Record {
	return Record{
		Callbacks:        atomic.LoadUint64(&theSlot.callbacks),
		CallbackFn:       atomic.LoadUintptr(&theSlot.callbackFn),
		CallbackFrame:    atomic.LoadUintptr(&theSlot.callbackFrame),
		CallbackN:        atomic.LoadUint64(&theSlot.callbackN),
		CallbackCtxt:     atomic.LoadUintptr(&theSlot.callbackCtxt),
		CallbackMisalign: atomic.LoadUint64(&theSlot.callbackMisalign),
		Calls:            atomic.LoadUint64(&theSlot.calls),
		CallBlock:        atomic.LoadUintptr(&theSlot.callBlock),
	}
}
