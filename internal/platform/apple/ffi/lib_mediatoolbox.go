//go:build darwin

package ffi

import (
	"unsafe"
)

// MediaToolbox's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type mediaToolboxCalls interface {
	//c0:fn symMTAudioProcessingTapCreate
	MTAudioProcessingTapCreate(allocator uintptr, callbacks unsafe.Pointer, flags uint32, tapOut *uintptr) int32
	//c0:fn symMTAudioProcessingTapGetSourceAudio
	MTAudioProcessingTapGetSourceAudio(tap uintptr, numberFrames int64, bufferListInOut unsafe.Pointer, flagsOut *uint32, timeRangeOut uintptr, numberFramesOut *int64) int32
}

var (
	symMTAudioProcessingTapCreate         uintptr
	symMTAudioProcessingTapGetSourceAudio uintptr
)

func init() {
	mediaToolboxLib.bind(&symMTAudioProcessingTapCreate, "MTAudioProcessingTapCreate")
	mediaToolboxLib.bind(&symMTAudioProcessingTapGetSourceAudio, "MTAudioProcessingTapGetSourceAudio")
}
