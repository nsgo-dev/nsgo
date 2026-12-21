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
	CVBufferSetAttachment(buffer uintptr, key uintptr, value uintptr, attachmentMode uint32)
	//c0:fn symCVPixelBufferCreate
	CVPixelBufferCreate(allocator uintptr, width int, height int, pixelFormatType uint32, pixelBufferAttributes uintptr, pixelBufferOut *uintptr) int32
}

// CoreVideo's functions that are leaves, each group saying why.
//
//c0:c noreenter
type coreVideoLeaves interface {
	// Pixel buffers and surfaces are read and locked in C alone.
	//c0:fn symCVPixelBufferGetBaseAddress
	CVPixelBufferGetBaseAddress(pixelBuffer uintptr) uintptr
	//c0:fn symCVPixelBufferGetBaseAddressOfPlane
	CVPixelBufferGetBaseAddressOfPlane(pixelBuffer uintptr, planeIndex int) unsafe.Pointer
	//c0:fn symCVPixelBufferGetBytesPerRow
	CVPixelBufferGetBytesPerRow(pixelBuffer uintptr) uintptr
	//c0:fn symCVPixelBufferGetBytesPerRowOfPlane
	CVPixelBufferGetBytesPerRowOfPlane(pixelBuffer uintptr, planeIndex int) int
	//c0:fn symCVPixelBufferGetHeight
	CVPixelBufferGetHeight(pixelBuffer uintptr) int
	//c0:fn symCVPixelBufferGetHeightOfPlane
	CVPixelBufferGetHeightOfPlane(pixelBuffer uintptr, planeIndex int) int
	//c0:fn symCVPixelBufferGetIOSurface
	CVPixelBufferGetIOSurface(pixelBuffer uintptr) uintptr
	//c0:fn symCVPixelBufferGetPixelFormatType
	CVPixelBufferGetPixelFormatType(pixelBuffer uintptr) uint32
	//c0:fn symCVPixelBufferGetPlaneCount
	CVPixelBufferGetPlaneCount(pixelBuffer uintptr) int
	//c0:fn symCVPixelBufferGetTypeID
	CVPixelBufferGetTypeID() uintptr
	//c0:fn symCVPixelBufferGetWidth
	CVPixelBufferGetWidth(pixelBuffer uintptr) int
	//c0:fn symCVPixelBufferLockBaseAddress
	CVPixelBufferLockBaseAddress(pixelBuffer uintptr, lockFlags uint64) int32
	//c0:fn symCVPixelBufferUnlockBaseAddress
	CVPixelBufferUnlockBaseAddress(pixelBuffer uintptr, unlockFlags uint64) int32
	//c0:fn symCVPixelBufferIsPlanar
	CVPixelBufferIsPlanar(pixelBuffer uintptr) bool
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
