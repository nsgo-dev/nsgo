//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func AttributesSetUINT32(self uintptr, guidKey unsafe.Pointer, unValue uintptr) {
	comCall(self, 21, uintptr(guidKey), unValue)
}

func AttributesSetUnknown(self uintptr, guidKey unsafe.Pointer, pUnknown uintptr) uintptr {
	return comCall(self, 27, uintptr(guidKey), pUnknown)
}

func D3DCreateTexture2D(self uintptr, pDesc unsafe.Pointer, pInitialData unsafe.Pointer, ppTexture2D unsafe.Pointer) uintptr {
	return comCall(self, 5, uintptr(pDesc), uintptr(pInitialData), uintptr(ppTexture2D))
}

func FactoryCreateInstance(self uintptr, dwFlags uintptr, pAttr uintptr, ppPlayer unsafe.Pointer) uintptr {
	return comCall(self, 3, dwFlags, pAttr, uintptr(ppPlayer))
}

func ManagerResetDevice(self uintptr, pUnkDevice uintptr, resetToken uintptr) uintptr {
	return comCall(self, 7, pUnkDevice, resetToken)
}

func MeGetCurrentTime(self uintptr) float64 {
	return comCallDouble(self, 16)
}

func MeGetDuration(self uintptr) float64 {
	return comCallDouble(self, 19)
}

func MeGetNativeVideoSize(self uintptr, cx *uint32, cy *uint32) {
	comCall(self, 40, uintptr(unsafe.Pointer(cx)), uintptr(unsafe.Pointer(cy)))
}

func MeIsEnded(self uintptr) uintptr {
	return comCall(self, 27)
}

func MeIsPaused(self uintptr) uintptr {
	return comCall(self, 20)
}

func MeOnVideoStreamTick(self uintptr, pPts *int64) uintptr {
	return comCall(self, 44, uintptr(unsafe.Pointer(pPts)))
}

func MePause(self uintptr) uintptr {
	return comCall(self, 33)
}

func MeSetSource(self uintptr, pUrl uintptr) uintptr {
	return comCall(self, 6, pUrl)
}

func MeShutdown(self uintptr) {
	comCall(self, 42)
}

func MeTransferVideoFrame(self uintptr, pDstSurf uintptr, pSrc uintptr, pDst unsafe.Pointer, pBorderClr *uint32) uintptr {
	return comCall(self, 43, pDstSurf, pSrc, uintptr(pDst), uintptr(unsafe.Pointer(pBorderClr)))
}

func MePlay(self uintptr) uintptr {
	return comCall(self, 32)
}

func MeSetMuted(self uintptr, muted uintptr) uintptr {
	return comCall(self, 35, muted)
}

func MeSetLoop(self uintptr, loop uintptr) uintptr {
	return comCall(self, 31, loop)
}

func MeSetVolume(self uintptr, volume float64) uintptr {
	return comCall(self, 37, uintptr(uint32(math.Float64bits(volume))), uintptr(math.Float64bits(volume)>>32))
}

func MeGetVolume(self uintptr) float64 {
	return comCallDouble(self, 36)
}

func MeSetPlaybackRate(self uintptr, rate float64) uintptr {
	return comCall(self, 24, uintptr(uint32(math.Float64bits(rate))), uintptr(math.Float64bits(rate)>>32))
}

func MeSetDefaultPlaybackRate(self uintptr, rate float64) uintptr {
	return comCall(self, 22, uintptr(uint32(math.Float64bits(rate))), uintptr(math.Float64bits(rate)>>32))
}

func MeSetCurrentTime(self uintptr, seekTime float64) uintptr {
	return comCall(self, 17, uintptr(uint32(math.Float64bits(seekTime))), uintptr(math.Float64bits(seekTime)>>32))
}

func MeSetPreload(self uintptr, preload uintptr) uintptr {
	return comCall(self, 10, preload)
}

func MeIsSeeking(self uintptr) uintptr {
	return comCall(self, 15)
}

func MeHasAudio(self uintptr) uintptr {
	return comCall(self, 39)
}
