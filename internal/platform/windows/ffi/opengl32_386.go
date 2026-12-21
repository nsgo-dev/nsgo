//go:build windows

package ffi

import (
	"unsafe"
)

func WGLCreateContext(hdc uintptr) uintptr {
	r, _, _ := procWGLCreateContext.Call(hdc)
	return r
}

func WGLDeleteContext(hglrc uintptr) {
	procWGLDeleteContext.Call(hglrc)
}

func WGLGetProcAddress(lpszProc *byte) uintptr {
	r, _, _ := procWGLGetProcAddress.Call(uintptr(unsafe.Pointer(lpszProc)))
	return r
}

func WGLMakeCurrent(hdc uintptr, hglrc uintptr) uintptr {
	r, _, _ := procWGLMakeCurrent.Call(hdc, hglrc)
	return r
}
