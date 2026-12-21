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

// NativeExtLog is the native extension host's Log entry, which package nativeext gives the extensions it loads.
var NativeExtLog func(host, level, msg, n uintptr) uintptr

//c0:callback conv=c target=nativeExtLog
type nativeExtLogCB func(host, level, msg, n uintptr) uintptr

func nativeExtLog(host, level, msg, n uintptr) uintptr { return NativeExtLog(host, level, msg, n) }

// NativeExtLogCallback returns the C function calling NativeExtLog.
func NativeExtLogCallback() uintptr { return nativeExtLogCBAddr() }

// NativeExtPostEngine is the native extension host's PostEngine entry, which package nativeext gives the extensions it loads.
var NativeExtPostEngine func(host, task, data, outID uintptr) uintptr

//c0:callback conv=c target=nativeExtPostEngine
type nativeExtPostEngineCB func(host, task, data, outID uintptr) uintptr

func nativeExtPostEngine(host, task, data, outID uintptr) uintptr {
	return NativeExtPostEngine(host, task, data, outID)
}

// NativeExtPostEngineCallback returns the C function calling NativeExtPostEngine.
func NativeExtPostEngineCallback() uintptr { return nativeExtPostEngineCBAddr() }

// NativeExtCancelTask is the native extension host's CancelTask entry, which package nativeext gives the extensions it loads.
var NativeExtCancelTask func(host, id uintptr) uintptr

//c0:callback conv=c target=nativeExtCancelTask
type nativeExtCancelTaskCB func(host, id uintptr) uintptr

func nativeExtCancelTask(host, id uintptr) uintptr { return NativeExtCancelTask(host, id) }

// NativeExtCancelTaskCallback returns the C function calling NativeExtCancelTask.
func NativeExtCancelTaskCallback() uintptr { return nativeExtCancelTaskCBAddr() }

// NativeExtInvokeHost is the native extension host's InvokeHost entry, which package nativeext gives the extensions it loads.
var NativeExtInvokeHost func(host, request uintptr) uintptr

//c0:callback conv=c target=nativeExtInvokeHost
type nativeExtInvokeHostCB func(host, request uintptr) uintptr

func nativeExtInvokeHost(host, request uintptr) uintptr { return NativeExtInvokeHost(host, request) }

// NativeExtInvokeHostCallback returns the C function calling NativeExtInvokeHost.
func NativeExtInvokeHostCallback() uintptr { return nativeExtInvokeHostCBAddr() }

// NativeExtCreateResource is the native extension host's CreateResource entry, which package nativeext gives the extensions it loads.
var NativeExtCreateResource func(host, kind, release, data, outHandle uintptr) uintptr

//c0:callback conv=c target=nativeExtCreateResource
type nativeExtCreateResourceCB func(host, kind, release, data, outHandle uintptr) uintptr

func nativeExtCreateResource(host, kind, release, data, outHandle uintptr) uintptr {
	return NativeExtCreateResource(host, kind, release, data, outHandle)
}

// NativeExtCreateResourceCallback returns the C function calling NativeExtCreateResource.
func NativeExtCreateResourceCallback() uintptr { return nativeExtCreateResourceCBAddr() }

// NativeExtReleaseHandle is the native extension host's ReleaseHandle entry, which package nativeext gives the extensions it loads.
var NativeExtReleaseHandle func(host, handle uintptr) uintptr

//c0:callback conv=c target=nativeExtReleaseHandle
type nativeExtReleaseHandleCB func(host, handle uintptr) uintptr

func nativeExtReleaseHandle(host, handle uintptr) uintptr {
	return NativeExtReleaseHandle(host, handle)
}

// NativeExtReleaseHandleCallback returns the C function calling NativeExtReleaseHandle.
func NativeExtReleaseHandleCallback() uintptr { return nativeExtReleaseHandleCBAddr() }
