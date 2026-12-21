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
	CompositionEndComposition(self uintptr, ec uintptr) uintptr
	//c0:slot 3
	CompositionGetRange(self uintptr, rng unsafe.Pointer) uintptr
	//c0:slot 9
	ContextGetActiveView(self uintptr, view unsafe.Pointer) uintptr
	//c0:slot 3
	ContextRequestEditSession(self uintptr, client uintptr, session unsafe.Pointer, tfESSyncReadWrite uintptr, hrSession *uintptr) uintptr
	//c0:slot 3
	ContextStartComposition(self uintptr, ec uintptr, rng uintptr, sink unsafe.Pointer, composition unsafe.Pointer) uintptr
	//c0:slot 4
	ContextViewGetTextExt(self uintptr, ec uintptr, rng uintptr, r unsafe.Pointer, clipped *int32) uintptr
	//c0:slot 4
	RangeSetText(self uintptr, ec uintptr, a1 uintptr, units *uint16, a3 uintptr) uintptr
	//c0:slot 3
	ThreadMgrActivate(self uintptr, client *uint32) uintptr
	//c0:slot 4
	ThreadMgrDeactivate(self uintptr)
}
