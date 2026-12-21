//go:build darwin

package ffi

import (
	"structs"
	"unsafe"
)

// RunMetrics is what a CTRunDelegate reports of an inline attachment.
// NewRunMetrics puts it in C memory, the delegate's refCon, which
// CoreText frees through the delegate's dealloc, free itself: Go's
// collector never sees it, and no Go pointer is left with C.
type RunMetrics struct {
	_                      structs.HostLayout
	Ascent, Descent, Width float64
}

// CoreText asks a run delegate's metrics as it lays out every line with
// an attachment; each getter is a native function c0 generates that loads
// the field from the refCon without entering Go.
//
//c0:leaf_getter field=Ascent
type runAscentCB func(refCon *RunMetrics) float64

//c0:leaf_getter field=Descent
type runDescentCB func(refCon *RunMetrics) float64

//c0:leaf_getter field=Width
type runWidthCB func(refCon *RunMetrics) float64

// NewRunMetrics returns C memory holding m, for a CTRunDelegate's refCon
// with RunDelegateCallbacks' functions, whose dealloc frees it.
func NewRunMetrics(m RunMetrics) uintptr {
	p := (*RunMetrics)(malloc(unsafe.Sizeof(m)))
	if p == nil {
		panic("ffi: out of memory")
	}
	*p = m
	return uintptr(unsafe.Pointer(p))
}

// RunDelegateCallbacks returns CTRunDelegateCallbacks' functions for a
// refCon of NewRunMetrics: dealloc is libc's free.
func RunDelegateCallbacks() (dealloc, ascent, descent, width uintptr) {
	return libcFree, runAscentCBAddr(), runDescentCBAddr(), runWidthCBAddr()
}

// FreeRunMetrics frees a refCon of NewRunMetrics that no delegate took.
func FreeRunMetrics(ref uintptr) {
	free(*(*unsafe.Pointer)(unsafe.Pointer(&ref)))
}
