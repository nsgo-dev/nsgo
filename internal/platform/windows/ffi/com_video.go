//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of video.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type videoMethods interface {
	//c0:slot 21
	AttributesSetUINT32(self uintptr, mfMediaEngineOutputFormat unsafe.Pointer, dxgiFormatBGRA uintptr)
	//c0:slot 27
	AttributesSetUnknown(self uintptr, mfMediaEngineCallback unsafe.Pointer, notify uintptr) uintptr
	//c0:slot 3
	FactoryCreateInstance(self uintptr, flags uintptr, attributes uintptr, engine unsafe.Pointer) uintptr
	//c0:slot 7
	ManagerResetDevice(self uintptr, d3d uintptr, mfManagerToken uintptr) uintptr
	//c0:slot 16
	MeGetCurrentTime(self uintptr) float64
	//c0:slot 19
	MeGetDuration(self uintptr) float64
	//c0:slot 40
	MeGetNativeVideoSize(self uintptr, w *uint32, h *uint32)
	//c0:slot 27
	MeIsEnded(self uintptr) uintptr
	//c0:slot 20
	MeIsPaused(self uintptr) uintptr
	//c0:slot 44
	MeOnVideoStreamTick(self uintptr, pts *int64) uintptr
	//c0:slot 33
	MePause(self uintptr) uintptr
	//c0:slot 6
	MeSetSource(self uintptr, bstr uintptr) uintptr
	//c0:slot 42
	MeShutdown(self uintptr)
	//c0:slot 43
	MeTransferVideoFrame(self uintptr, texture uintptr, a1 uintptr, r unsafe.Pointer, black *uint32) uintptr
}

// Leaves: Direct3D 11's device, immediate context and DXGI's adapters run no application code.
//
//c0:com noreenter
type videoDirect3d interface {
	//c0:slot 5
	D3DCreateTexture2D(self uintptr, desc unsafe.Pointer, data unsafe.Pointer, tex unsafe.Pointer) uintptr
}

// The media engine's playback methods reenter: the engine may ask the app's notify callback or marshal to another apartment.
//
//c0:com
type mediaEngineMethods interface {
	//c0:slot 32
	MePlay(self uintptr) uintptr
	//c0:slot 35
	MeSetMuted(self uintptr, muted uintptr) uintptr
	//c0:slot 31
	MeSetLoop(self uintptr, loop uintptr) uintptr
	//c0:slot 37
	MeSetVolume(self uintptr, volume float64) uintptr
	//c0:slot 36
	MeGetVolume(self uintptr) float64
	//c0:slot 24
	MeSetPlaybackRate(self uintptr, rate float64) uintptr
	//c0:slot 22
	MeSetDefaultPlaybackRate(self uintptr, rate float64) uintptr
	//c0:slot 17
	MeSetCurrentTime(self uintptr, seconds float64) uintptr
	//c0:slot 10
	MeSetPreload(self uintptr, preload uintptr) uintptr
}

// The media engine's state queries reenter as its other methods do.
//
//c0:com
type mediaEngineQueries interface {
	//c0:slot 15
	MeIsSeeking(self uintptr) uintptr
	//c0:slot 39
	MeHasAudio(self uintptr) uintptr
}
