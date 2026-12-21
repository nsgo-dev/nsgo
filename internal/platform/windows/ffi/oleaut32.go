//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of oleaut32.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type oleaut32Calls interface {
	//c0:fn procSafeArrayDestroy.Addr()
	SafeArrayDestroy(arr uintptr)
	//c0:fn procVariantClear.Addr()
	VariantClear(v unsafe.Pointer)
}

// Leaves: allocating and freeing memory and strings releases no object.
//
//c0:c noreenter
type oleaut32Strings interface {
	//c0:fn procSafeArrayAccessData.Addr()
	SafeArrayAccessData(arr uintptr, data unsafe.Pointer) uintptr
	//c0:fn procSafeArrayCreateVector.Addr()
	SafeArrayCreateVector(vtUnknown uintptr, a1 uintptr, a2 uintptr) uintptr
	//c0:fn procSafeArrayGetUBound.Addr()
	SafeArrayGetUBound(arr uintptr, a1 uintptr, upper *int32)
	//c0:fn procSafeArrayUnaccessData.Addr()
	SafeArrayUnaccessData(arr uintptr)
	//c0:fn procSysAllocString.Addr()
	SysAllocString(a0 *uint16) uintptr
	//c0:fn procSysFreeString.Addr()
	SysFreeString(activity unsafe.Pointer)
	//c0:fn procSysStringLen.Addr()
	SysStringLen(bstr *uint16) uintptr
}
