//go:build darwin

package ffi

import (
	"unsafe"
)

// AudioToolbox's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type audioToolboxCalls interface {
	//c0:fn symAudioComponentFindNext
	AudioComponentFindNext(a0 uintptr, a1 unsafe.Pointer) uintptr
	//c0:fn symAudioComponentInstanceDispose
	AudioComponentInstanceDispose(a0 uintptr) int32
	//c0:fn symAudioComponentInstanceNew
	AudioComponentInstanceNew(a0 uintptr, a1 *uintptr) int32
	//c0:fn symAudioOutputUnitStart
	AudioOutputUnitStart(a0 uintptr) int32
	//c0:fn symAudioOutputUnitStop
	AudioOutputUnitStop(a0 uintptr) int32
	//c0:fn symAudioUnitInitialize
	AudioUnitInitialize(a0 uintptr) int32
	//c0:fn symAudioUnitReset
	AudioUnitReset(a0 uintptr, a1 uint32, a2 uint32) int32
	//c0:fn symAudioUnitSetProperty
	AudioUnitSetProperty(a0 uintptr, a1 uint32, a2 uint32, a3 uint32, a4 unsafe.Pointer, a5 uint32) int32
}

var (
	symAudioComponentFindNext        uintptr
	symAudioComponentInstanceDispose uintptr
	symAudioComponentInstanceNew     uintptr
	symAudioOutputUnitStart          uintptr
	symAudioOutputUnitStop           uintptr
	symAudioUnitInitialize           uintptr
	symAudioUnitReset                uintptr
	symAudioUnitSetProperty          uintptr
)

func init() {
	audioToolboxLib.bind(&symAudioComponentFindNext, "AudioComponentFindNext")
	audioToolboxLib.bind(&symAudioComponentInstanceDispose, "AudioComponentInstanceDispose")
	audioToolboxLib.bind(&symAudioComponentInstanceNew, "AudioComponentInstanceNew")
	audioToolboxLib.bind(&symAudioOutputUnitStart, "AudioOutputUnitStart")
	audioToolboxLib.bind(&symAudioOutputUnitStop, "AudioOutputUnitStop")
	audioToolboxLib.bind(&symAudioUnitInitialize, "AudioUnitInitialize")
	audioToolboxLib.bind(&symAudioUnitReset, "AudioUnitReset")
	audioToolboxLib.bind(&symAudioUnitSetProperty, "AudioUnitSetProperty")
}
