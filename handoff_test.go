// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

//go:build linux && !android && (amd64 || arm64)

package purego_test

import (
	"fmt"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/internal/handofftest"
	"github.com/ebitengine/purego/internal/load"
)

// startHandoffWorker starts a goroutine locked to its thread that runs the
// worker loop of handofftest, and returns the thread id of the worker. The
// cleanup removes the handoffs and ends the worker.
func startHandoffWorker(t *testing.T) int {
	t.Helper()
	handofftest.Setup(purego.SyscallXAddress(), purego.Crosscall2Address())
	tids := make(chan int)
	done := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)
		tids <- syscall.Gettid()
		purego.SyscallN(handofftest.WorkerLoop())
	}()
	tid := <-tids
	t.Cleanup(func() {
		purego.SetHandoff(0, 0)
		purego.SyscallN(handofftest.StopWorker())
		<-done
	})
	return tid
}

func openHandoffLibrary(t *testing.T, name string) uintptr {
	t.Helper()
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

func openHandoffLibc(t *testing.T) uintptr {
	t.Helper()
	name, err := getSystemLibrary()
	if err != nil {
		t.Fatalf("couldn't get system library: %s", err)
	}
	return openHandoffLibrary(t, name)
}

// sortWithCallback sorts values with qsort of libc, whose comparator is a
// callback of NewCallback, and returns the thread ids on which the comparator
// ran.
func sortWithCallback(t *testing.T, libc uintptr, values []int32) []int {
	t.Helper()
	var qsort func(base unsafe.Pointer, n, size uintptr, compare uintptr)
	purego.RegisterLibFunc(&qsort, libc, "qsort")
	var tids []int
	compare := purego.NewCallback(func(a, b *int32) int32 {
		tids = append(tids, syscall.Gettid())
		return *a - *b
	})
	qsort(unsafe.Pointer(&values[0]), uintptr(len(values)), unsafe.Sizeof(values[0]), compare)
	return tids
}

func TestRegisterFuncHandoffWithoutHandoff(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	libc := openHandoffLibc(t)
	before := handofftest.Read()

	var gettid func() int32
	purego.RegisterFuncHandoff(&gettid, mustDlsym(t, libc, "gettid"))
	if got, want := int(gettid()), syscall.Gettid(); got != want {
		t.Errorf("gettid() ran on thread %d, want the calling thread %d", got, want)
	}

	values := []int32{5, 3, 9, 1, 7}
	tids := sortWithCallback(t, libc, values)
	if !slices.Equal(values, []int32{1, 3, 5, 7, 9}) {
		t.Errorf("qsort() result %v, want sorted values", values)
	}
	for _, tid := range tids {
		if tid != syscall.Gettid() {
			t.Errorf("callback ran on thread %d, want the calling thread %d", tid, syscall.Gettid())
		}
	}

	if after := handofftest.Read(); after.Calls != before.Calls || after.Callbacks != before.Callbacks {
		t.Errorf("a handoff ran without SetHandoff: before %+v, after %+v", before, after)
	}
}

type handoffTriple struct {
	A, B, C int64
}

func TestCallHandoff(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	libc := openHandoffLibc(t)
	libm := openHandoffLibrary(t, "libm.so.6")
	worker := startHandoffWorker(t)
	purego.SetHandoff(handofftest.CallHandoff(), 0)

	var gettid, gettidDirect func() int32
	purego.RegisterFuncHandoff(&gettid, mustDlsym(t, libc, "gettid"))
	purego.RegisterFunc(&gettidDirect, mustDlsym(t, libc, "gettid"))
	var hypot func(x, y float64) float64
	purego.RegisterFuncHandoff(&hypot, mustDlsym(t, libm, "hypot"))
	var hypotf func(x, y float32) float32
	purego.RegisterFuncHandoff(&hypotf, mustDlsym(t, libm, "hypotf"))
	var snprintf func(buf *byte, n uintptr, format string, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10 int64) int32
	purego.RegisterFuncHandoff(&snprintf, mustDlsym(t, libc, "snprintf"))
	var triple func(a, b, c int64) handoffTriple
	purego.RegisterFuncHandoff(&triple, handofftest.Triple())

	before := handofftest.Read()

	if got := int(gettid()); got != worker {
		t.Errorf("gettid() ran on thread %d, want the worker thread %d", got, worker)
	}
	if got, want := int(gettidDirect()), syscall.Gettid(); got != want {
		t.Errorf("gettid() of RegisterFunc ran on thread %d, want the calling thread %d", got, want)
	}
	if got := hypot(3, 4); got != 5 {
		t.Errorf("hypot(3, 4) = %v, want 5", got)
	}
	if got := hypotf(6, 8); got != 10 {
		t.Errorf("hypotf(6, 8) = %v, want 10", got)
	}
	// The ten integers after the format pass on the stack on amd64 and arm64.
	buf := make([]byte, 64)
	const format = "%ld %ld %ld %ld %ld %ld %ld %ld %ld %ld\x00"
	n := snprintf(&buf[0], uintptr(len(buf)), format, 1, -2, 3, -4, 5, -6, 7, -8, 9, -10)
	if got, want := string(buf[:max(n, 0)]), fmt.Sprint(1, -2, 3, -4, 5, -6, 7, -8, 9, -10); got != want {
		t.Errorf("snprintf() wrote %q, want %q", got, want)
	}
	if got, want := triple(11, -22, 33), (handoffTriple{11, -22, 33}); got != want {
		t.Errorf("triple() = %+v, want %+v", got, want)
	}

	after := handofftest.Read()
	if got := after.Calls - before.Calls; got != 5 {
		t.Errorf("the call handoff ran %d times, want 5", got)
	}
	if after.CallBlock == 0 {
		t.Errorf("the call handoff received a nil block")
	}
	if after.Callbacks != before.Callbacks {
		t.Errorf("the callback handoff ran without being installed")
	}
}

func TestCallbackHandoff(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	libc := openHandoffLibc(t)
	worker := startHandoffWorker(t)
	purego.SetHandoff(0, handofftest.CallbackHandoff())

	before := handofftest.Read()
	values := []int32{42, -7, 13, 0, 99, -50, 8, 21}
	tids := sortWithCallback(t, libc, values)
	after := handofftest.Read()

	if !slices.Equal(values, []int32{-50, -7, 0, 8, 13, 21, 42, 99}) {
		t.Errorf("qsort() result %v, want sorted values", values)
	}
	if len(tids) == 0 {
		t.Fatalf("qsort() called no callback")
	}
	for _, tid := range tids {
		if tid != worker {
			t.Errorf("callback ran on thread %d, want the worker thread %d", tid, worker)
		}
	}
	if got := after.Callbacks - before.Callbacks; got != uint64(len(tids)) {
		t.Errorf("the callback handoff ran %d times for %d callbacks", got, len(tids))
	}
	if got, want := after.CallbackFn, purego.CallbackWrapAddress(); got != want {
		t.Errorf("the callback handoff received fn %#x, want callbackWrap %#x", got, want)
	}
	if after.CallbackFrame == 0 {
		t.Errorf("the callback handoff received a nil frame")
	}
	if after.CallbackN != 0 || after.CallbackCtxt != 0 {
		t.Errorf("the callback handoff received n %d and ctxt %#x, want 0 and 0", after.CallbackN, after.CallbackCtxt)
	}
	if after.CallbackMisalign != 0 {
		t.Errorf("the callback handoff was called with a stack pointer misaligned by %d bytes, want 16-byte alignment", after.CallbackMisalign)
	}
	if after.Calls != before.Calls {
		t.Errorf("the call handoff ran without being installed")
	}
}

func mustDlsym(t *testing.T, lib uintptr, name string) uintptr {
	t.Helper()
	sym, err := load.OpenSymbol(lib, name)
	if err != nil {
		t.Fatalf("OpenSymbol(%q) failed: %v", name, err)
	}
	return sym
}
