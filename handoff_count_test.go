// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

//go:build (darwin || linux) && !android && (amd64 || arm64)

package purego_test

import (
	"slices"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/internal/handofftest"
	"github.com/ebitengine/purego/internal/load"
)

// installCountingHandoffs installs the counting handoffs of handofftest, which
// finish each call and callback on the calling thread, and removes them in the
// cleanup.
func installCountingHandoffs(t *testing.T) {
	t.Helper()
	handofftest.SetupCount(purego.SyscallXAddress(), purego.Crosscall2Address())
	purego.SetHandoff(handofftest.CountCall(), handofftest.CountCallback())
	t.Cleanup(func() { purego.SetHandoff(0, 0) })
}

func openCountingLibc(t *testing.T) uintptr {
	t.Helper()
	name, err := getSystemLibrary()
	if err != nil {
		t.Fatalf("couldn't get system library: %s", err)
	}
	lib, err := load.OpenLibrary(name)
	if err != nil {
		t.Fatalf("OpenLibrary(%q) failed: %v", name, err)
	}
	t.Cleanup(func() {
		if err := load.CloseLibrary(lib); err != nil {
			t.Errorf("CloseLibrary(%q) failed: %v", name, err)
		}
	})
	return lib
}

// The call handoff receives each call of a function of RegisterFuncHandoff and
// no call of a function of RegisterFunc, and the callback handoff receives each
// callback of NewCallback, on every system whose callback stub has the hook.
func TestHandoffsReceiveTheirCallsAndCallbacks(t *testing.T) {
	installCountingHandoffs(t)
	libc := openCountingLibc(t)
	labs, err := purego.Dlsym(libc, "labs")
	if err != nil {
		t.Fatal(err)
	}
	var handedOff, direct func(int64) int64
	purego.RegisterFuncHandoff(&handedOff, labs)
	purego.RegisterFunc(&direct, labs)

	before := handofftest.ReadCounts()
	if got := handedOff(-7); got != 7 {
		t.Fatalf("labs(-7) through the call handoff = %d, want 7", got)
	}
	if got := direct(-9); got != 9 {
		t.Fatalf("labs(-9) without the call handoff = %d, want 9", got)
	}
	afterCalls := handofftest.ReadCounts()
	if afterCalls.Calls != before.Calls+1 {
		t.Errorf("the call handoff received %d calls, want 1", afterCalls.Calls-before.Calls)
	}

	var qsort func(base unsafe.Pointer, n, size uintptr, compare uintptr)
	purego.RegisterLibFunc(&qsort, libc, "qsort")
	compare := purego.NewCallback(func(a, b *int32) int32 { return *a - *b })
	values := []int32{3, 1, 2}
	qsort(unsafe.Pointer(&values[0]), uintptr(len(values)), unsafe.Sizeof(values[0]), compare)
	if !slices.Equal(values, []int32{1, 2, 3}) {
		t.Fatalf("qsort through the callback handoff sorted %v, want [1 2 3]", values)
	}
	after := handofftest.ReadCounts()
	if after.Callbacks == afterCalls.Callbacks {
		t.Errorf("the callback handoff received no callback of qsort")
	}
	if after.Calls != afterCalls.Calls {
		t.Errorf("the call handoff received %d calls of qsort, a function of RegisterLibFunc", after.Calls-afterCalls.Calls)
	}
}
