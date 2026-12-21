//go:build darwin

package ffi

import (
	"unsafe"
)

// Accelerate's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type accelerateCalls interface {
	//c0:fn symVImageBufferInitWithCGImage
	VImageBufferInitWithCGImage(buf unsafe.Pointer, format unsafe.Pointer, backgroundColor uintptr, image uintptr, flags uint32) int
}

var (
	symVImageBufferInitWithCGImage uintptr
)

func init() {
	accelerateLib.bind(&symVImageBufferInitWithCGImage, "vImageBuffer_InitWithCGImage")
}
