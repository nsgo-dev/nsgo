//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func AttributesSetUINT32(self uintptr, mfMediaEngineOutputFormat unsafe.Pointer, dxgiFormatBGRA uintptr) {
	comCall(self, 21, uintptr(mfMediaEngineOutputFormat), dxgiFormatBGRA)
}

func AttributesSetUnknown(self uintptr, mfMediaEngineCallback unsafe.Pointer, notify uintptr) uintptr {
	return comCall(self, 27, uintptr(mfMediaEngineCallback), notify)
}

func D3DCreateTexture2D(self uintptr, desc unsafe.Pointer, data unsafe.Pointer, tex unsafe.Pointer) uintptr {
	return comCall(self, 5, uintptr(desc), uintptr(data), uintptr(tex))
}

func FactoryCreateInstance(self uintptr, flags uintptr, attributes uintptr, engine unsafe.Pointer) uintptr {
	return comCall(self, 3, flags, attributes, uintptr(engine))
}

func ManagerResetDevice(self uintptr, d3d uintptr, mfManagerToken uintptr) uintptr {
	return comCall(self, 7, d3d, mfManagerToken)
}

func MeGetCurrentTime(self uintptr) float64 {
	return comCallDouble(self, 16)
}

func MeGetDuration(self uintptr) float64 {
	return comCallDouble(self, 19)
}

func MeGetNativeVideoSize(self uintptr, w *uint32, h *uint32) {
	comCall(self, 40, uintptr(unsafe.Pointer(w)), uintptr(unsafe.Pointer(h)))
}

func MeIsEnded(self uintptr) uintptr {
	return comCall(self, 27)
}

func MeIsPaused(self uintptr) uintptr {
	return comCall(self, 20)
}

func MeOnVideoStreamTick(self uintptr, pts *int64) uintptr {
	return comCall(self, 44, uintptr(unsafe.Pointer(pts)))
}

func MePause(self uintptr) uintptr {
	return comCall(self, 33)
}

func MeSetSource(self uintptr, bstr uintptr) uintptr {
	return comCall(self, 6, bstr)
}

func MeShutdown(self uintptr) {
	comCall(self, 42)
}

func MeTransferVideoFrame(self uintptr, texture uintptr, a1 uintptr, r unsafe.Pointer, black *uint32) uintptr {
	return comCall(self, 43, texture, a1, uintptr(r), uintptr(unsafe.Pointer(black)))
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

func MeSetCurrentTime(self uintptr, seconds float64) uintptr {
	return comCall(self, 17, uintptr(uint32(math.Float64bits(seconds))), uintptr(math.Float64bits(seconds)>>32))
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
