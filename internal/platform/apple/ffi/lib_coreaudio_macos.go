//go:build darwin && !ios

package ffi

import (
	"unsafe"
)

// CoreAudio's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type coreAudioCallsMacos interface {
	//c0:fn symAudioObjectAddPropertyListener
	AudioObjectAddPropertyListener(inObjectID uint32, inAddress unsafe.Pointer, inListener uintptr, inClientData uintptr) int32
	//c0:fn symAudioObjectGetPropertyData
	AudioObjectGetPropertyData(inObjectID uint32, inAddress unsafe.Pointer, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, ioDataSize *uint32, outData unsafe.Pointer) int32
	//c0:fn symAudioObjectGetPropertyDataSize
	AudioObjectGetPropertyDataSize(inObjectID uint32, inAddress unsafe.Pointer, inQualifierDataSize uint32, inQualifierData unsafe.Pointer, outDataSize *uint32) int32
	//c0:fn symAudioObjectRemovePropertyListener
	AudioObjectRemovePropertyListener(inObjectID uint32, inAddress unsafe.Pointer, inListener uintptr, inClientData uintptr) int32
	//c0:fn symAudioHardwareCreateAggregateDevice
	AudioHardwareCreateAggregateDevice(inDescription uintptr, outDeviceID *uint32) int32
	//c0:fn symAudioHardwareDestroyAggregateDevice
	AudioHardwareDestroyAggregateDevice(inDeviceID uint32) int32
}

var (
	symAudioObjectAddPropertyListener      uintptr
	symAudioObjectGetPropertyData          uintptr
	symAudioObjectGetPropertyDataSize      uintptr
	symAudioObjectRemovePropertyListener   uintptr
	symAudioHardwareCreateAggregateDevice  uintptr
	symAudioHardwareDestroyAggregateDevice uintptr
)

func init() {
	coreAudioLib.bind(&symAudioObjectAddPropertyListener, "AudioObjectAddPropertyListener")
	coreAudioLib.bind(&symAudioObjectGetPropertyData, "AudioObjectGetPropertyData")
	coreAudioLib.bind(&symAudioObjectGetPropertyDataSize, "AudioObjectGetPropertyDataSize")
	coreAudioLib.bind(&symAudioObjectRemovePropertyListener, "AudioObjectRemovePropertyListener")
	coreAudioLib.bind(&symAudioHardwareCreateAggregateDevice, "AudioHardwareCreateAggregateDevice")
	coreAudioLib.bind(&symAudioHardwareDestroyAggregateDevice, "AudioHardwareDestroyAggregateDevice")
}
