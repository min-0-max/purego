// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

//go:build (darwin || linux) && (amd64 || arm64)

package purego

import "unsafe"

// callHandoff, when not 0, is the C function int handoff(void *block) that
// runs the syscallArgs block of a function registered with
// RegisterFuncHandoff in place of syscallX.
var callHandoff uintptr

// callbackHandoff, when not 0, is the C function
// void handoff(void *fn, void *frame, int n, uintptr_t ctxt) that callbackasm1
// calls in place of crosscall2, with the arguments of crosscall2.
var callbackHandoff uintptr

// SetHandoff installs the call handoff and the callback handoff, two C
// functions that decide on which thread a call or a callback runs. A value of
// 0 removes the handoff, and purego then calls syscallX or crosscall2
// directly. The program installs the handoffs before any call or callback that
// they must handle runs, and removes them only while no such call or callback
// runs.
//
// The call handoff receives the argument block of a call to a function
// registered with RegisterFuncHandoff and finishes the call by calling
// syscallX (see SyscallXAddress) with the block on a thread of its choice
// before it returns. The callback handoff receives the arguments of crosscall2
// for each callback that C makes into a function of NewCallback and finishes
// the callback by calling crosscall2 (see Crosscall2Address) with the same
// arguments on a thread of its choice before it returns; the results are in
// the frame when it returns.
func SetHandoff(call, callback uintptr) {
	callHandoff = call
	callbackHandoff = callback
}

// RegisterFuncHandoff registers fptr as RegisterFunc does. While a call
// handoff is installed with SetHandoff, each call of fptr passes its argument
// block to the call handoff in place of calling cfn on the calling thread.
func RegisterFuncHandoff(fptr any, cfn uintptr) {
	registerFunc(fptr, cfn, &callHandoff)
}

// SyscallXAddress returns the address of the C function
// int syscallX(void *block), which calls the function of an argument block
// and stores its results in the block.
func SyscallXAddress() uintptr {
	return syscallXABI0
}

//go:linkname __crosscall2 crosscall2
var __crosscall2 byte

// Crosscall2Address returns the address of the C function
// void crosscall2(void *fn, void *frame, int n, uintptr_t ctxt), which enters
// Go on the calling thread.
func Crosscall2Address() uintptr {
	return uintptr(unsafe.Pointer(&__crosscall2))
}
