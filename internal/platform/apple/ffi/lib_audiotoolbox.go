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
	AudioComponentFindNext(inComponent uintptr, inDesc unsafe.Pointer) uintptr
	//c0:fn symAudioComponentInstanceDispose
	AudioComponentInstanceDispose(inInstance uintptr) int32
	//c0:fn symAudioComponentInstanceNew
	AudioComponentInstanceNew(inComponent uintptr, outInstance *uintptr) int32
	//c0:fn symAudioOutputUnitStart
	AudioOutputUnitStart(ci uintptr) int32
	//c0:fn symAudioOutputUnitStop
	AudioOutputUnitStop(ci uintptr) int32
	//c0:fn symAudioUnitInitialize
	AudioUnitInitialize(inUnit uintptr) int32
	//c0:fn symAudioUnitReset
	AudioUnitReset(inUnit uintptr, inScope uint32, inElement uint32) int32
	//c0:fn symAudioUnitSetProperty
	AudioUnitSetProperty(inUnit uintptr, inID uint32, inScope uint32, inElement uint32, inData unsafe.Pointer, inDataSize uint32) int32
	//c0:fn symAudioUnitGetProperty
	AudioUnitGetProperty(inUnit uintptr, inID uint32, inScope uint32, inElement uint32, outData unsafe.Pointer, ioDataSize *uint32) int32
	//c0:fn symAudioUnitUninitialize
	AudioUnitUninitialize(inUnit uintptr) int32
	//c0:fn symAudioUnitRender
	AudioUnitRender(inUnit uintptr, ioActionFlags *uint32, inTimeStamp unsafe.Pointer, inOutputBusNumber uint32, inNumberFrames uint32, ioData unsafe.Pointer) int32
	//c0:fn symAudioQueueNewInput
	AudioQueueNewInput(format unsafe.Pointer, callback, user, runLoop, mode uintptr, flags uint32, queue *uintptr) int32
	//c0:fn symAudioQueueAllocateBuffer
	AudioQueueAllocateBuffer(inAQ uintptr, inBufferByteSize uint32, outBuffer unsafe.Pointer) int32
	//c0:fn symAudioQueueEnqueueBuffer
	AudioQueueEnqueueBuffer(inAQ uintptr, inBuffer unsafe.Pointer, inNumPacketDescs uint32, inPacketDescs uintptr) int32
	//c0:fn symAudioQueueStart
	AudioQueueStart(queue, startTime uintptr) int32
	//c0:fn symAudioQueueStop
	AudioQueueStop(inAQ uintptr, inImmediate bool) int32
	//c0:fn symAudioQueueDispose
	AudioQueueDispose(inAQ uintptr, inImmediate bool) int32
	//c0:fn symAudioQueueSetProperty
	AudioQueueSetProperty(inAQ uintptr, inID uint32, inData unsafe.Pointer, inDataSize uint32) int32
	//c0:fn symAudioQueueGetProperty
	AudioQueueGetProperty(inAQ uintptr, inID uint32, outData unsafe.Pointer, ioDataSize *uint32) int32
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
