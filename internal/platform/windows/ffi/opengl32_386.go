//go:build windows

package ffi

import (
	"unsafe"
)

func WGLCreateContext(param0 uintptr) uintptr {
	r, _, _ := procWGLCreateContext.Call(param0)
	return r
}

func WGLDeleteContext(param0 uintptr) {
	procWGLDeleteContext.Call(param0)
}

func WGLGetProcAddress(param0 *byte) uintptr {
	r, _, _ := procWGLGetProcAddress.Call(uintptr(unsafe.Pointer(param0)))
	return r
}

func WGLMakeCurrent(param0 uintptr, param1 uintptr) uintptr {
	r, _, _ := procWGLMakeCurrent.Call(param0, param1)
	return r
}
