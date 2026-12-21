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
	AsyncInfoErrCode(self uintptr, errHR *uint32)
	//c0:slot 24
	AttributesSetGUID(self uintptr, mfDevSourceAttrSourceType unsafe.Pointer, mfDevSourceAttrVidCapGUID unsafe.Pointer) uintptr
	//c0:slot 7
	BitmapBufPlaneDesc(self uintptr, a0 uintptr, plane unsafe.Pointer) uintptr
	//c0:slot 6
	ClosableClose(self uintptr)
	//c0:slot 6
	FrameReaderAddArrived(self uintptr, handler uintptr, token unsafe.Pointer) uintptr
	//c0:slot 7
	FrameReaderRemoveArrived(self uintptr, value uintptr)
	//c0:slot 9
	FrameReaderStartAsync(self uintptr, op unsafe.Pointer) uintptr
	//c0:slot 10
	FrameReaderStopAsync(self uintptr, stopOp unsafe.Pointer) uintptr
	//c0:slot 8
	FrameReaderTryAcquire(self uintptr, frameRef unsafe.Pointer) uintptr
	//c0:slot 12
	FrameRefVideoFrame(self uintptr, videoFrame unsafe.Pointer) uintptr
	//c0:slot 6
	FrameSourceInfo(self uintptr, info unsafe.Pointer) uintptr
	//c0:slot 8
	FrameSourceInfoKind(self uintptr, kind *int32) uintptr
	//c0:slot 6
	IterableFirst(self uintptr, iter unsafe.Pointer) uintptr
	//c0:slot 6
	IteratorCurrent(self uintptr, pair unsafe.Pointer) uintptr
	//c0:slot 7
	IteratorHasCur(self uintptr, has *byte) uintptr
	//c0:slot 8
	IteratorMoveNext(self uintptr, moved *byte) uintptr
	//c0:slot 7
	KvpValue(self uintptr, src unsafe.Pointer) uintptr
	//c0:slot 11
	MC5CreateFrameReaderSub(self uintptr, source uintptr, subtype uintptr, op unsafe.Pointer) uintptr
	//c0:slot 9
	MC5FrameSources(self uintptr, sources unsafe.Pointer) uintptr
	//c0:slot 11
	MCInit5SetMemoryPref(self uintptr, memoryPreferenceCPU uintptr)
	//c0:slot 9
	MCInit5SetSharingMode(self uintptr, sharingModeSharedReadOnly uintptr)
	//c0:slot 10
	MCInitSetStreamingMode(self uintptr, streamingCaptureModeVideo uintptr)
	//c0:slot 7
	MCInitWithSettings(self uintptr, settings uintptr, op unsafe.Pointer) uintptr
	//c0:slot 3
	MemBufByteAccessGet(self uintptr, dataPtr unsafe.Pointer, capacity *uint32) uintptr
	//c0:slot 6
	MemBufCreateRef(self uintptr, memRef unsafe.Pointer) uintptr
	//c0:slot 15
	SoftBitmapLockBuffer(self uintptr, bitmapAccessRead uintptr, buf unsafe.Pointer) uintptr
	//c0:slot 6
	SoftBitmapPixelFormat(self uintptr, format *int32) uintptr
	//c0:slot 9
	SoftBitmapPixelHeight(self uintptr, h *int32) uintptr
	//c0:slot 8
	SoftBitmapPixelWidth(self uintptr, w *int32) uintptr
	//c0:slot 8
	VideoFrameSoftBitmap(self uintptr, bmp unsafe.Pointer) uintptr
}
