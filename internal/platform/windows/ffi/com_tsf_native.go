//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of tsf_native.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type tsfNativeMethods interface {
	//c0:slot 6
	CompositionEndComposition(self uintptr, ecWrite uintptr) uintptr
	//c0:slot 3
	CompositionGetRange(self uintptr, ppRange unsafe.Pointer) uintptr
	//c0:slot 9
	ContextGetActiveView(self uintptr, ppView unsafe.Pointer) uintptr
	//c0:slot 3
	ContextRequestEditSession(self uintptr, tid uintptr, pes unsafe.Pointer, dwFlags uintptr, phrSession *uintptr) uintptr
	//c0:slot 3
	ContextStartComposition(self uintptr, ecWrite uintptr, pCompositionRange uintptr, pSink unsafe.Pointer, ppComposition unsafe.Pointer) uintptr
	//c0:slot 4
	ContextViewGetTextExt(self uintptr, ec uintptr, pRange uintptr, prc unsafe.Pointer, pfClipped *int32) uintptr
	//c0:slot 4
	RangeSetText(self uintptr, ec uintptr, dwFlags uintptr, pchText *uint16, cch uintptr) uintptr
	//c0:slot 3
	ThreadMgrActivate(self uintptr, ptid *uint32) uintptr
	//c0:slot 4
	ThreadMgrDeactivate(self uintptr)
}
