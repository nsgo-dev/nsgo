//go:build darwin && !ios

package ffi

import "unsafe"

// A callback's target is a named function of this package, as c0 calls
// it directly; it forwards to a hook the backend sets once, before it
// hands the callback's address to the system, so the backend keeps the
// implementation, a closure included.

// RootHitTest implements a macOS surface's hitTest:, set by
// internal/platform/macos before it registers the class.
var RootHitTest func(self, cmd uintptr, p CGPoint) uintptr

//c0:callback conv=c target=rootHitTest
type rootHitTestCB func(self, cmd uintptr, p CGPoint) uintptr

func rootHitTest(self, cmd uintptr, p CGPoint) uintptr { return RootHitTest(self, cmd, p) }

// RootHitTestIMP returns the hitTest: implementation calling RootHitTest.
func RootHitTestIMP() uintptr { return rootHitTestCBAddr() }

// AudioRouteChanged is a CoreAudio property listener following the default
// devices, set by internal/platform/apple.
var AudioRouteChanged func(object, n uint32, addresses unsafe.Pointer, client uintptr) int32

//c0:callback conv=c target=audioRouteChanged
type audioRouteChangedCB func(object, n uint32, addresses unsafe.Pointer, client uintptr) int32

func audioRouteChanged(object, n uint32, addresses unsafe.Pointer, client uintptr) int32 {
	return AudioRouteChanged(object, n, addresses, client)
}

// AudioRouteChangedCallback returns the C function calling AudioRouteChanged.
func AudioRouteChangedCallback() uintptr { return audioRouteChangedCBAddr() }

// AudioDeviceChanged is a CoreAudio property listener following an output
// stream's device, set by internal/platform/apple.
var AudioDeviceChanged func(object, n uint32, addresses unsafe.Pointer, client uintptr) int32

//c0:callback conv=c target=audioDeviceChanged
type audioDeviceChangedCB func(object, n uint32, addresses unsafe.Pointer, client uintptr) int32

func audioDeviceChanged(object, n uint32, addresses unsafe.Pointer, client uintptr) int32 {
	return AudioDeviceChanged(object, n, addresses, client)
}

// AudioDeviceChangedCallback returns the C function calling AudioDeviceChanged.
func AudioDeviceChangedCallback() uintptr { return audioDeviceChangedCBAddr() }

// HotKeyPressed is the Carbon event handler of global hot keys, set by
// internal/platform/macos.
var HotKeyPressed func(next, event, data uintptr) uintptr

//c0:callback conv=c target=hotKeyPressed
type hotKeyPressedCB func(next, event, data uintptr) uintptr

func hotKeyPressed(next, event, data uintptr) uintptr { return HotKeyPressed(next, event, data) }

// HotKeyPressedCallback returns the C function calling HotKeyPressed.
func HotKeyPressedCallback() uintptr { return hotKeyPressedCBAddr() }

// VoiceRouteChanged hears the default devices change for package audio/voice.
var VoiceRouteChanged func(object uint32, n uint32, addresses unsafe.Pointer, client uintptr) int32

//c0:callback conv=c target=voiceRouteChanged
type voiceRouteChangedCB func(object uint32, n uint32, addresses unsafe.Pointer, client uintptr) int32

func voiceRouteChanged(object uint32, n uint32, addresses unsafe.Pointer, client uintptr) int32 {
	return VoiceRouteChanged(object, n, addresses, client)
}

// VoiceRouteChangedCallback returns the C function calling VoiceRouteChanged.
func VoiceRouteChangedCallback() uintptr { return voiceRouteChangedCBAddr() }

// VoiceDeviceAlive hears a voice stream's device stop being alive, for package audio/voice.
var VoiceDeviceAlive func(object uint32, n uint32, addresses unsafe.Pointer, client uintptr) int32

//c0:callback conv=c target=voiceDeviceAlive
type voiceDeviceAliveCB func(object uint32, n uint32, addresses unsafe.Pointer, client uintptr) int32

func voiceDeviceAlive(object uint32, n uint32, addresses unsafe.Pointer, client uintptr) int32 {
	return VoiceDeviceAlive(object, n, addresses, client)
}

// VoiceDeviceAliveCallback returns the C function calling VoiceDeviceAlive.
func VoiceDeviceAliveCallback() uintptr { return voiceDeviceAliveCBAddr() }

// MicrophoneDevicesChanged hears the HAL's devices or default input change, for package microphone.
var MicrophoneDevicesChanged func(object uint32, n uint32, addresses unsafe.Pointer, client uintptr) int32

//c0:callback conv=c target=microphoneDevicesChanged
type microphoneDevicesChangedCB func(object uint32, n uint32, addresses unsafe.Pointer, client uintptr) int32

func microphoneDevicesChanged(object uint32, n uint32, addresses unsafe.Pointer, client uintptr) int32 {
	return MicrophoneDevicesChanged(object, n, addresses, client)
}

// MicrophoneDevicesChangedCallback returns the C function calling MicrophoneDevicesChanged.
func MicrophoneDevicesChangedCallback() uintptr { return microphoneDevicesChangedCBAddr() }
