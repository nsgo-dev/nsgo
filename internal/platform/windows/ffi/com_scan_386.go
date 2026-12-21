//go:build windows

package ffi

import (
	"unsafe"
)

func AsyncInfoErrCode(self uintptr, errHR *uint32) {
	comCall(self, 8, uintptr(unsafe.Pointer(errHR)))
}

func AttributesSetGUID(self uintptr, mfDevSourceAttrSourceType unsafe.Pointer, mfDevSourceAttrVidCapGUID unsafe.Pointer) uintptr {
	return comCall(self, 24, uintptr(mfDevSourceAttrSourceType), uintptr(mfDevSourceAttrVidCapGUID))
}

func BitmapBufPlaneDesc(self uintptr, a0 uintptr, plane unsafe.Pointer) uintptr {
	return comCall(self, 7, a0, uintptr(plane))
}

func ClosableClose(self uintptr) {
	comCall(self, 6)
}

func FrameReaderAddArrived(self uintptr, handler uintptr, token unsafe.Pointer) uintptr {
	return comCall(self, 6, handler, uintptr(token))
}

func FrameReaderRemoveArrived(self uintptr, value uintptr) {
	comCall(self, 7, value)
}

func FrameReaderStartAsync(self uintptr, op unsafe.Pointer) uintptr {
	return comCall(self, 9, uintptr(op))
}

func FrameReaderStopAsync(self uintptr, stopOp unsafe.Pointer) uintptr {
	return comCall(self, 10, uintptr(stopOp))
}

func FrameReaderTryAcquire(self uintptr, frameRef unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(frameRef))
}

func FrameRefVideoFrame(self uintptr, videoFrame unsafe.Pointer) uintptr {
	return comCall(self, 12, uintptr(videoFrame))
}

func FrameSourceInfo(self uintptr, info unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(info))
}

func FrameSourceInfoKind(self uintptr, kind *int32) uintptr {
	return comCall(self, 8, uintptr(unsafe.Pointer(kind)))
}

func IterableFirst(self uintptr, iter unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(iter))
}

func IteratorCurrent(self uintptr, pair unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(pair))
}

func IteratorHasCur(self uintptr, has *byte) uintptr {
	return comCall(self, 7, uintptr(unsafe.Pointer(has)))
}

func IteratorMoveNext(self uintptr, moved *byte) uintptr {
	return comCall(self, 8, uintptr(unsafe.Pointer(moved)))
}

func KvpValue(self uintptr, src unsafe.Pointer) uintptr {
	return comCall(self, 7, uintptr(src))
}

func MC5CreateFrameReaderSub(self uintptr, source uintptr, subtype uintptr, op unsafe.Pointer) uintptr {
	return comCall(self, 11, source, subtype, uintptr(op))
}

func MC5FrameSources(self uintptr, sources unsafe.Pointer) uintptr {
	return comCall(self, 9, uintptr(sources))
}

func MCInit5SetMemoryPref(self uintptr, memoryPreferenceCPU uintptr) {
	comCall(self, 11, memoryPreferenceCPU)
}

func MCInit5SetSharingMode(self uintptr, sharingModeSharedReadOnly uintptr) {
	comCall(self, 9, sharingModeSharedReadOnly)
}

func MCInitSetStreamingMode(self uintptr, streamingCaptureModeVideo uintptr) {
	comCall(self, 10, streamingCaptureModeVideo)
}

func MCInitWithSettings(self uintptr, settings uintptr, op unsafe.Pointer) uintptr {
	return comCall(self, 7, settings, uintptr(op))
}

func MemBufByteAccessGet(self uintptr, dataPtr unsafe.Pointer, capacity *uint32) uintptr {
	return comCall(self, 3, uintptr(dataPtr), uintptr(unsafe.Pointer(capacity)))
}

func MemBufCreateRef(self uintptr, memRef unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(memRef))
}

func SoftBitmapLockBuffer(self uintptr, bitmapAccessRead uintptr, buf unsafe.Pointer) uintptr {
	return comCall(self, 15, bitmapAccessRead, uintptr(buf))
}

func SoftBitmapPixelFormat(self uintptr, format *int32) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(format)))
}

func SoftBitmapPixelHeight(self uintptr, h *int32) uintptr {
	return comCall(self, 9, uintptr(unsafe.Pointer(h)))
}

func SoftBitmapPixelWidth(self uintptr, w *int32) uintptr {
	return comCall(self, 8, uintptr(unsafe.Pointer(w)))
}

func VideoFrameSoftBitmap(self uintptr, bmp unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(bmp))
}
