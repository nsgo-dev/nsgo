//go:build darwin

package ffi

import (
	"unsafe"
)

// CoreVideo's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type coreVideoCalls interface {
	//c0:fn symCVBufferSetAttachment
	CVBufferSetAttachment(a0 uintptr, a1 uintptr, a2 uintptr, a3 uint32)
	//c0:fn symCVPixelBufferCreate
	CVPixelBufferCreate(alloc uintptr, w int, h int, format uint32, attrs uintptr, out *uintptr) int32
}

// CoreVideo's functions that are leaves, each group saying why.
//
//c0:c noreenter
type coreVideoLeaves interface {
	// Pixel buffers and surfaces are read and locked in C alone.
	//c0:fn symCVPixelBufferGetBaseAddress
	CVPixelBufferGetBaseAddress(a0 uintptr) uintptr
	//c0:fn symCVPixelBufferGetBaseAddressOfPlane
	CVPixelBufferGetBaseAddressOfPlane(a0 uintptr, a1 int) unsafe.Pointer
	//c0:fn symCVPixelBufferGetBytesPerRow
	CVPixelBufferGetBytesPerRow(a0 uintptr) uintptr
	//c0:fn symCVPixelBufferGetBytesPerRowOfPlane
	CVPixelBufferGetBytesPerRowOfPlane(a0 uintptr, a1 int) int
	//c0:fn symCVPixelBufferGetHeight
	CVPixelBufferGetHeight(a0 uintptr) int
	//c0:fn symCVPixelBufferGetHeightOfPlane
	CVPixelBufferGetHeightOfPlane(a0 uintptr, a1 int) int
	//c0:fn symCVPixelBufferGetIOSurface
	CVPixelBufferGetIOSurface(a0 uintptr) uintptr
	//c0:fn symCVPixelBufferGetPixelFormatType
	CVPixelBufferGetPixelFormatType(a0 uintptr) uint32
	//c0:fn symCVPixelBufferGetPlaneCount
	CVPixelBufferGetPlaneCount(a0 uintptr) int
	//c0:fn symCVPixelBufferGetTypeID
	CVPixelBufferGetTypeID() uintptr
	//c0:fn symCVPixelBufferGetWidth
	CVPixelBufferGetWidth(a0 uintptr) int
	//c0:fn symCVPixelBufferLockBaseAddress
	CVPixelBufferLockBaseAddress(a0 uintptr, a1 uint64) int32
	//c0:fn symCVPixelBufferUnlockBaseAddress
	CVPixelBufferUnlockBaseAddress(a0 uintptr, a1 uint64) int32
	//c0:fn symCVPixelBufferIsPlanar
	CVPixelBufferIsPlanar(a0 uintptr) bool
}

var (
	symCVBufferSetAttachment              uintptr
	symCVPixelBufferCreate                uintptr
	symCVPixelBufferGetBaseAddress        uintptr
	symCVPixelBufferGetBaseAddressOfPlane uintptr
	symCVPixelBufferGetBytesPerRow        uintptr
	symCVPixelBufferGetBytesPerRowOfPlane uintptr
	symCVPixelBufferGetHeight             uintptr
	symCVPixelBufferGetHeightOfPlane      uintptr
	symCVPixelBufferGetIOSurface          uintptr
	symCVPixelBufferGetPixelFormatType    uintptr
	symCVPixelBufferGetPlaneCount         uintptr
	symCVPixelBufferGetTypeID             uintptr
	symCVPixelBufferGetWidth              uintptr
	symCVPixelBufferLockBaseAddress       uintptr
	symCVPixelBufferUnlockBaseAddress     uintptr
	symCVPixelBufferIsPlanar              uintptr
)

func init() {
	coreVideoLib.bind(&symCVBufferSetAttachment, "CVBufferSetAttachment")
	coreVideoLib.bind(&symCVPixelBufferCreate, "CVPixelBufferCreate")
	coreVideoLib.bind(&symCVPixelBufferGetBaseAddress, "CVPixelBufferGetBaseAddress")
	coreVideoLib.bind(&symCVPixelBufferGetBaseAddressOfPlane, "CVPixelBufferGetBaseAddressOfPlane")
	coreVideoLib.bind(&symCVPixelBufferGetBytesPerRow, "CVPixelBufferGetBytesPerRow")
	coreVideoLib.bind(&symCVPixelBufferGetBytesPerRowOfPlane, "CVPixelBufferGetBytesPerRowOfPlane")
	coreVideoLib.bind(&symCVPixelBufferGetHeight, "CVPixelBufferGetHeight")
	coreVideoLib.bind(&symCVPixelBufferGetHeightOfPlane, "CVPixelBufferGetHeightOfPlane")
	coreVideoLib.bind(&symCVPixelBufferGetIOSurface, "CVPixelBufferGetIOSurface")
	coreVideoLib.bind(&symCVPixelBufferGetPixelFormatType, "CVPixelBufferGetPixelFormatType")
	coreVideoLib.bind(&symCVPixelBufferGetPlaneCount, "CVPixelBufferGetPlaneCount")
	coreVideoLib.bind(&symCVPixelBufferGetTypeID, "CVPixelBufferGetTypeID")
	coreVideoLib.bind(&symCVPixelBufferGetWidth, "CVPixelBufferGetWidth")
	coreVideoLib.bind(&symCVPixelBufferLockBaseAddress, "CVPixelBufferLockBaseAddress")
	coreVideoLib.bind(&symCVPixelBufferUnlockBaseAddress, "CVPixelBufferUnlockBaseAddress")
	coreVideoLib.bind(&symCVPixelBufferIsPlanar, "CVPixelBufferIsPlanar")
}
