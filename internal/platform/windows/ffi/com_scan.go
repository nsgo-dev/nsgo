//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of scan.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type scanMethods interface {
	//c0:slot 8
	AsyncInfoErrCode(self uintptr, errorCode *uint32)
	//c0:slot 24
	AttributesSetGUID(self uintptr, guidKey unsafe.Pointer, guidValue unsafe.Pointer) uintptr
	//c0:slot 7
	BitmapBufPlaneDesc(self uintptr, index uintptr, value unsafe.Pointer) uintptr
	//c0:slot 6
	ClosableClose(self uintptr)
	//c0:slot 6
	FrameReaderAddArrived(self uintptr, handler uintptr, token unsafe.Pointer) uintptr
	//c0:slot 7
	FrameReaderRemoveArrived(self uintptr, token uintptr)
	//c0:slot 9
	FrameReaderStartAsync(self uintptr, operation unsafe.Pointer) uintptr
	//c0:slot 10
	FrameReaderStopAsync(self uintptr, action unsafe.Pointer) uintptr
	//c0:slot 8
	FrameReaderTryAcquire(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 12
	FrameRefVideoFrame(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 6
	FrameSourceInfo(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 8
	FrameSourceInfoKind(self uintptr, value *int32) uintptr
	//c0:slot 6
	IterableFirst(self uintptr, first unsafe.Pointer) uintptr
	//c0:slot 6
	IteratorCurrent(self uintptr, current unsafe.Pointer) uintptr
	//c0:slot 7
	IteratorHasCur(self uintptr, hasCurrent *byte) uintptr
	//c0:slot 8
	IteratorMoveNext(self uintptr, hasCurrent *byte) uintptr
	//c0:slot 7
	KvpValue(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 11
	MC5CreateFrameReaderSub(self uintptr, inputSource uintptr, outputSubtype uintptr, value unsafe.Pointer) uintptr
	//c0:slot 9
	MC5FrameSources(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 11
	MCInit5SetMemoryPref(self uintptr, value uintptr)
	//c0:slot 9
	MCInit5SetSharingMode(self uintptr, value uintptr)
	//c0:slot 10
	MCInitSetStreamingMode(self uintptr, value uintptr)
	//c0:slot 7
	MCInitWithSettings(self uintptr, mediaCaptureInitializationSettings uintptr, asyncInfo unsafe.Pointer) uintptr
	//c0:slot 3
	MemBufByteAccessGet(self uintptr, value unsafe.Pointer, capacity *uint32) uintptr
	//c0:slot 6
	MemBufCreateRef(self uintptr, reference unsafe.Pointer) uintptr
	//c0:slot 15
	SoftBitmapLockBuffer(self uintptr, mode uintptr, value unsafe.Pointer) uintptr
	//c0:slot 6
	SoftBitmapPixelFormat(self uintptr, value *int32) uintptr
	//c0:slot 9
	SoftBitmapPixelHeight(self uintptr, value *int32) uintptr
	//c0:slot 8
	SoftBitmapPixelWidth(self uintptr, value *int32) uintptr
	//c0:slot 8
	VideoFrameSoftBitmap(self uintptr, value unsafe.Pointer) uintptr
}
