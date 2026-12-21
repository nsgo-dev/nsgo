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
	//c0:fn symAudioUnitGetProperty
	AudioUnitGetProperty(a0 uintptr, a1 uint32, a2 uint32, a3 uint32, a4 unsafe.Pointer, a5 *uint32) int32
	//c0:fn symAudioUnitUninitialize
	AudioUnitUninitialize(a0 uintptr) int32
	//c0:fn symAudioUnitRender
	AudioUnitRender(unit uintptr, flags *uint32, stamp unsafe.Pointer, bus uint32, frames uint32, data unsafe.Pointer) int32
	//c0:fn symAudioQueueNewInput
	AudioQueueNewInput(format unsafe.Pointer, callback, user, runLoop, mode uintptr, flags uint32, queue *uintptr) int32
	//c0:fn symAudioQueueAllocateBuffer
	AudioQueueAllocateBuffer(queue uintptr, size uint32, buffer unsafe.Pointer) int32
	//c0:fn symAudioQueueEnqueueBuffer
	AudioQueueEnqueueBuffer(queue uintptr, buffer unsafe.Pointer, packets uint32, descriptions uintptr) int32
	//c0:fn symAudioQueueStart
	AudioQueueStart(queue, startTime uintptr) int32
	//c0:fn symAudioQueueStop
	AudioQueueStop(queue uintptr, immediate bool) int32
	//c0:fn symAudioQueueDispose
	AudioQueueDispose(queue uintptr, immediate bool) int32
	//c0:fn symAudioQueueSetProperty
	AudioQueueSetProperty(queue uintptr, property uint32, data unsafe.Pointer, size uint32) int32
	//c0:fn symAudioQueueGetProperty
	AudioQueueGetProperty(queue uintptr, property uint32, data unsafe.Pointer, size *uint32) int32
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
	symAudioUnitGetProperty          uintptr
	symAudioUnitUninitialize         uintptr
	symAudioUnitRender               uintptr
	symAudioQueueNewInput            uintptr
	symAudioQueueAllocateBuffer      uintptr
	symAudioQueueEnqueueBuffer       uintptr
	symAudioQueueStart               uintptr
	symAudioQueueStop                uintptr
	symAudioQueueDispose             uintptr
	symAudioQueueSetProperty         uintptr
	symAudioQueueGetProperty         uintptr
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
	audioToolboxLib.bind(&symAudioUnitGetProperty, "AudioUnitGetProperty")
	audioToolboxLib.bind(&symAudioUnitUninitialize, "AudioUnitUninitialize")
	audioToolboxLib.bind(&symAudioUnitRender, "AudioUnitRender")
	audioToolboxLib.bind(&symAudioQueueNewInput, "AudioQueueNewInput")
	audioToolboxLib.bind(&symAudioQueueAllocateBuffer, "AudioQueueAllocateBuffer")
	audioToolboxLib.bind(&symAudioQueueEnqueueBuffer, "AudioQueueEnqueueBuffer")
	audioToolboxLib.bind(&symAudioQueueStart, "AudioQueueStart")
	audioToolboxLib.bind(&symAudioQueueStop, "AudioQueueStop")
	audioToolboxLib.bind(&symAudioQueueDispose, "AudioQueueDispose")
	audioToolboxLib.bind(&symAudioQueueSetProperty, "AudioQueueSetProperty")
	audioToolboxLib.bind(&symAudioQueueGetProperty, "AudioQueueGetProperty")
}
