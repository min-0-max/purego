// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

//go:build (darwin || linux) && (amd64 || arm64)

package purego

import "unsafe"

// CallbackWrapAddress returns the address of the ABIInternal code of
// callbackWrap, which callbackasm1 passes as fn to crosscall2.
func CallbackWrapAddress() uintptr {
	return **(**uintptr)(unsafe.Pointer(&callbackWrap_call))
}
