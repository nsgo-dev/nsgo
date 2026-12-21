//go:build windows

package ffi

import (
	"unsafe"
)

func SafeArrayAccessData(psa uintptr, ppvData unsafe.Pointer) uintptr {
	r, _, _ := procSafeArrayAccessData.Call(psa, uintptr(ppvData))
	return r
}

func SafeArrayCreateVector(vt uintptr, lLbound uintptr, cElements uintptr) uintptr {
	r, _, _ := procSafeArrayCreateVector.Call(vt, lLbound, cElements)
	return r
}

func SafeArrayDestroy(psa uintptr) {
	procSafeArrayDestroy.Call(psa)
}

func SafeArrayGetUBound(psa uintptr, nDim uintptr, plUbound *int32) {
	procSafeArrayGetUBound.Call(psa, nDim, uintptr(unsafe.Pointer(plUbound)))
}

func SafeArrayUnaccessData(psa uintptr) {
	procSafeArrayUnaccessData.Call(psa)
}

func SysAllocString(psz *uint16) uintptr {
	r, _, _ := procSysAllocString.Call(uintptr(unsafe.Pointer(psz)))
	return r
}

func SysFreeString(bstrString unsafe.Pointer) {
	procSysFreeString.Call(uintptr(bstrString))
}

func SysStringLen(pbstr *uint16) uintptr {
	r, _, _ := procSysStringLen.Call(uintptr(unsafe.Pointer(pbstr)))
	return r
}

func VariantClear(pvarg unsafe.Pointer) {
	procVariantClear.Call(uintptr(pvarg))
}
