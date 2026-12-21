//go:build windows

package ffi

import (
	"unsafe"
)

func RtlGetVersion(v unsafe.Pointer) uintptr {
	r, _, _ := procRtlGetVersion.Call(uintptr(v))
	return r
}
