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
	AudioObjectAddPropertyListener(a0 uint32, a1 unsafe.Pointer, a2 uintptr, a3 uintptr) int32
	//c0:fn symAudioObjectGetPropertyData
	AudioObjectGetPropertyData(a0 uint32, a1 unsafe.Pointer, a2 uint32, a3 unsafe.Pointer, a4 *uint32, a5 unsafe.Pointer) int32
	//c0:fn symAudioObjectGetPropertyDataSize
	AudioObjectGetPropertyDataSize(a0 uint32, a1 unsafe.Pointer, a2 uint32, a3 unsafe.Pointer, a4 *uint32) int32
	//c0:fn symAudioObjectRemovePropertyListener
	AudioObjectRemovePropertyListener(a0 uint32, a1 unsafe.Pointer, a2 uintptr, a3 uintptr) int32
	//c0:fn symAudioHardwareCreateAggregateDevice
	AudioHardwareCreateAggregateDevice(description uintptr, device *uint32) int32
	//c0:fn symAudioHardwareDestroyAggregateDevice
	AudioHardwareDestroyAggregateDevice(device uint32) int32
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
