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
	SafeArrayDestroy(psa uintptr)
	//c0:fn procVariantClear.Addr()
	VariantClear(pvarg unsafe.Pointer)
}

// Leaves: allocating and freeing memory and strings releases no object.
//
//c0:c noreenter
type oleaut32Strings interface {
	//c0:fn procSafeArrayAccessData.Addr()
	SafeArrayAccessData(psa uintptr, ppvData unsafe.Pointer) uintptr
	//c0:fn procSafeArrayCreateVector.Addr()
	SafeArrayCreateVector(vt uintptr, lLbound uintptr, cElements uintptr) uintptr
	//c0:fn procSafeArrayGetUBound.Addr()
	SafeArrayGetUBound(psa uintptr, nDim uintptr, plUbound *int32)
	//c0:fn procSafeArrayUnaccessData.Addr()
	SafeArrayUnaccessData(psa uintptr)
	//c0:fn procSysAllocString.Addr()
	SysAllocString(psz *uint16) uintptr
	//c0:fn procSysFreeString.Addr()
	SysFreeString(bstrString unsafe.Pointer)
	//c0:fn procSysStringLen.Addr()
	SysStringLen(pbstr *uint16) uintptr
}
