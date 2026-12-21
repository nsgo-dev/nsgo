//go:build windows

package ffi

import (
	"unsafe"
)

func AsyncInfoErrCode(self uintptr, errorCode *uint32) {
	comCall(self, 8, uintptr(unsafe.Pointer(errorCode)))
}

func AttributesSetGUID(self uintptr, guidKey unsafe.Pointer, guidValue unsafe.Pointer) uintptr {
	return comCall(self, 24, uintptr(guidKey), uintptr(guidValue))
}

func BitmapBufPlaneDesc(self uintptr, index uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 7, index, uintptr(value))
}

func ClosableClose(self uintptr) {
	comCall(self, 6)
}

func FrameReaderAddArrived(self uintptr, handler uintptr, token unsafe.Pointer) uintptr {
	return comCall(self, 6, handler, uintptr(token))
}

func FrameReaderRemoveArrived(self uintptr, token uintptr) {
	comCall(self, 7, token)
}

func FrameReaderStartAsync(self uintptr, operation unsafe.Pointer) uintptr {
	return comCall(self, 9, uintptr(operation))
}

func FrameReaderStopAsync(self uintptr, action unsafe.Pointer) uintptr {
	return comCall(self, 10, uintptr(action))
}

func FrameReaderTryAcquire(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(value))
}

func FrameRefVideoFrame(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 12, uintptr(value))
}

func FrameSourceInfo(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(value))
}

func FrameSourceInfoKind(self uintptr, value *int32) uintptr {
	return comCall(self, 8, uintptr(unsafe.Pointer(value)))
}

func IterableFirst(self uintptr, first unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(first))
}

func IteratorCurrent(self uintptr, current unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(current))
}

func IteratorHasCur(self uintptr, hasCurrent *byte) uintptr {
	return comCall(self, 7, uintptr(unsafe.Pointer(hasCurrent)))
}

func IteratorMoveNext(self uintptr, hasCurrent *byte) uintptr {
	return comCall(self, 8, uintptr(unsafe.Pointer(hasCurrent)))
}

func KvpValue(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 7, uintptr(value))
}

func MC5CreateFrameReaderSub(self uintptr, inputSource uintptr, outputSubtype uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 11, inputSource, outputSubtype, uintptr(value))
}

func MC5FrameSources(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 9, uintptr(value))
}

func MCInit5SetMemoryPref(self uintptr, value uintptr) {
	comCall(self, 11, value)
}

func MCInit5SetSharingMode(self uintptr, value uintptr) {
	comCall(self, 9, value)
}

func MCInitSetStreamingMode(self uintptr, value uintptr) {
	comCall(self, 10, value)
}

func MCInitWithSettings(self uintptr, mediaCaptureInitializationSettings uintptr, asyncInfo unsafe.Pointer) uintptr {
	return comCall(self, 7, mediaCaptureInitializationSettings, uintptr(asyncInfo))
}

func MemBufByteAccessGet(self uintptr, value unsafe.Pointer, capacity *uint32) uintptr {
	return comCall(self, 3, uintptr(value), uintptr(unsafe.Pointer(capacity)))
}

func MemBufCreateRef(self uintptr, reference unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(reference))
}

func SoftBitmapLockBuffer(self uintptr, mode uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 15, mode, uintptr(value))
}

func SoftBitmapPixelFormat(self uintptr, value *int32) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(value)))
}

func SoftBitmapPixelHeight(self uintptr, value *int32) uintptr {
	return comCall(self, 9, uintptr(unsafe.Pointer(value)))
}

func SoftBitmapPixelWidth(self uintptr, value *int32) uintptr {
	return comCall(self, 8, uintptr(unsafe.Pointer(value)))
}

func VideoFrameSoftBitmap(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(value))
}
