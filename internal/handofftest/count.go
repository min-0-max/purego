// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

//go:build (darwin || linux) && (amd64 || arm64)

package handofftest

import "sync/atomic"

// countSlot holds the functions that the counting handoffs finish with and the
// number of calls and callbacks that they received.
type countSlot struct {
	syscallX, crosscall2 uintptr
	calls, callbacks     uint64
}

var theCounts countSlot

// The addresses of the C ABI functions in count_GOARCH.s.
var (
	countCallABI0     uintptr
	countCallbackABI0 uintptr
)

// SetupCount stores the addresses of syscallX and crosscall2, which the
// counting handoffs call. It is called before the handoffs are installed.
func SetupCount(syscallX, crosscall2 uintptr) {
	theCounts.syscallX = syscallX
	theCounts.crosscall2 = crosscall2
}

// CountCall returns the address of the C function int countCall(void *block),
// which counts the call and finishes it with syscallX on the calling thread.
// It needs no system call, so it serves on every system with a hook site.
func CountCall() uintptr { return countCallABI0 }

// CountCallback returns the address of the C function
// void countCallback(void *fn, void *frame, int n, uintptr_t ctxt), which
// counts the callback and finishes it with crosscall2 on the calling thread.
func CountCallback() uintptr { return countCallbackABI0 }

// Counts is the number of calls and callbacks that the counting handoffs
// received.
type Counts struct {
	Calls, Callbacks uint64
}

// ReadCounts returns the counts. It is called while no handoff runs.
func ReadCounts() Counts {
	return Counts{Calls: atomic.LoadUint64(&theCounts.calls), Callbacks: atomic.LoadUint64(&theCounts.callbacks)}
}
