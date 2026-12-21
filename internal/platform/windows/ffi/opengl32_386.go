//go:build windows

package ffi

import (
	"unsafe"
)

func WGLCreateContext(hdc uintptr) uintptr {
	r, _, _ := procWGLCreateContext.Call(hdc)
	return r
}

func WGLDeleteContext(bootRC uintptr) {
	procWGLDeleteContext.Call(bootRC)
}

func WGLGetProcAddress(cname *byte) uintptr {
	r, _, _ := procWGLGetProcAddress.Call(uintptr(unsafe.Pointer(cname)))
	return r
}

func WGLMakeCurrent(hdc uintptr, bootRC uintptr) uintptr {
	r, _, _ := procWGLMakeCurrent.Call(hdc, bootRC)
	return r
}
