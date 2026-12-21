//go:build linux && !android

package linux

import (
	"sync"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

var (
	mallocTrimOnce sync.Once
	mallocTrimSym  uintptr

	processHeapTrimmer = newHeapTrimmer(trimCHeap)
)

// resolveMallocTrim looks up glibc's malloc_trim once, returning 0
// on libcs without it (such as musl) so trimming degrades to a safe no-op.
func resolveMallocTrim() uintptr {
	mallocTrimOnce.Do(func() {
		mallocTrimSym = lookupMallocTrim()
	})
	return mallocTrimSym
}

func lookupMallocTrim() uintptr {
	if sym, err := purego.Dlsym(purego.RTLD_DEFAULT, "malloc_trim"); err == nil && sym != 0 {
		return sym
	}
	if libc, err := purego.Dlopen("libc.so.6", purego.RTLD_NOW|purego.RTLD_LOCAL); err == nil {
		if sym, err := purego.Dlsym(libc, "malloc_trim"); err == nil && sym != 0 {
			return sym
		}
	}
	return 0
}

// trimCHeap invokes glibc's malloc_trim(0) when available, returning true if
// memory was released back to the OS. It is a safe no-op on libcs without
// malloc_trim.
func trimCHeap() bool {
	sym := resolveMallocTrim()
	if sym == 0 {
		return false
	}
	return int32(ffi.CallLeaf(sym, 0)) != 0
}

func recordHeapDestroy(weight int) {
	if weight <= 0 || resolveMallocTrim() == 0 {
		return
	}
	processHeapTrimmer.recordViews(weight)
}

func recordSurfaceHeapDestroy() {
	if resolveMallocTrim() == 0 {
		return
	}
	processHeapTrimmer.recordSurfaceDestroy()
}

func trimCHeapNow() bool {
	if resolveMallocTrim() == 0 {
		return false
	}
	return processHeapTrimmer.trimNow()
}
