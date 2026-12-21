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
	MTAudioProcessingTapCreate(a0 uintptr, a1 unsafe.Pointer, a2 uint32, a3 *uintptr) int32
	//c0:fn symMTAudioProcessingTapGetSourceAudio
	MTAudioProcessingTapGetSourceAudio(a0 uintptr, a1 int64, a2 unsafe.Pointer, a3 *uint32, a4 uintptr, a5 *int64) int32
}

var (
	symMTAudioProcessingTapCreate         uintptr
	symMTAudioProcessingTapGetSourceAudio uintptr
)

func init() {
	mediaToolboxLib.bind(&symMTAudioProcessingTapCreate, "MTAudioProcessingTapCreate")
	mediaToolboxLib.bind(&symMTAudioProcessingTapGetSourceAudio, "MTAudioProcessingTapGetSourceAudio")
}
