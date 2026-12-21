//go:build windows

package ffi

import (
	"unsafe"
)

func SafeArrayAccessData(arr uintptr, data unsafe.Pointer) uintptr {
	r, _, _ := procSafeArrayAccessData.Call(arr, uintptr(data))
	return r
}

func SafeArrayCreateVector(vtUnknown uintptr, a1 uintptr, a2 uintptr) uintptr {
	r, _, _ := procSafeArrayCreateVector.Call(vtUnknown, a1, a2)
	return r
}

func SafeArrayDestroy(arr uintptr) {
	procSafeArrayDestroy.Call(arr)
}

func SafeArrayGetUBound(arr uintptr, a1 uintptr, upper *int32) {
	procSafeArrayGetUBound.Call(arr, a1, uintptr(unsafe.Pointer(upper)))
}

func SafeArrayUnaccessData(arr uintptr) {
	procSafeArrayUnaccessData.Call(arr)
}

func SysAllocString(a0 *uint16) uintptr {
	r, _, _ := procSysAllocString.Call(uintptr(unsafe.Pointer(a0)))
	return r
}

func SysFreeString(activity unsafe.Pointer) {
	procSysFreeString.Call(uintptr(activity))
}

func SysStringLen(bstr *uint16) uintptr {
	r, _, _ := procSysStringLen.Call(uintptr(unsafe.Pointer(bstr)))
	return r
}

func VariantClear(v unsafe.Pointer) {
	procVariantClear.Call(uintptr(v))
}
