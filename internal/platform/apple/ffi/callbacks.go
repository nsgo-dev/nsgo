//go:build darwin

package ffi

import (
	"github.com/ebitengine/purego/objc"
	"unsafe"
)

// A callback's target is a named function of this package, as c0 calls
// it directly; it forwards to a hook the backend sets once, before it
// hands the callback's address to the system, so the backend keeps the
// implementation, a closure included.

// ActivityEvent hears NSGoWidgetKit's presses of Live Activities' buttons
// and push tokens, set by package widget.
var ActivityEvent func(event int32, id, value uintptr)

//c0:callback conv=c target=activityEvent
type activityEventCB func(event int32, id, value uintptr)

func activityEvent(event int32, id, value uintptr) { ActivityEvent(event, id, value) }

// ActivityEventCallback returns the C function calling ActivityEvent.
func ActivityEventCallback() uintptr { return activityEventCBAddr() }

// AgeRangeAnswered hears an answer of the app's NSGoDeclaredAgeRange
// library, set by internal/platform/apple.
var AgeRangeAnswered func(id uint32, data *byte, n int)

//c0:callback conv=c target=ageRangeAnswered
type ageRangeAnsweredCB func(id uint32, data *byte, n int)

func ageRangeAnswered(id uint32, data *byte, n int) { AgeRangeAnswered(id, data, n) }

// AgeRangeAnsweredCallback returns the C function calling AgeRangeAnswered.
func AgeRangeAnsweredCallback() uintptr { return ageRangeAnsweredCBAddr() }

// StoreKitAnswered hears an answer of the app's NSGoStoreKit library, set by
// internal/platform/apple.
var StoreKitAnswered func(id uint32, data *byte, n int)

//c0:callback conv=c target=storeKitAnswered
type storeKitAnsweredCB func(id uint32, data *byte, n int)

func storeKitAnswered(id uint32, data *byte, n int) { StoreKitAnswered(id, data, n) }

// StoreKitAnsweredCallback returns the C function calling StoreKitAnswered.
func StoreKitAnsweredCallback() uintptr { return storeKitAnsweredCBAddr() }

// MonoAudioTap is an MTAudioProcessingTap's process callback, on the audio
// render thread, set by internal/platform/apple.
var MonoAudioTap func(tap uintptr, frames int64, flags uint32, bufferList unsafe.Pointer, framesOut *int64, flagsOut *uint32) uintptr

//c0:callback conv=c target=monoAudioTap
type monoAudioTapCB func(tap uintptr, frames int64, flags uint32, bufferList unsafe.Pointer, framesOut *int64, flagsOut *uint32) uintptr

func monoAudioTap(tap uintptr, frames int64, flags uint32, bufferList unsafe.Pointer, framesOut *int64, flagsOut *uint32) uintptr {
	return MonoAudioTap(tap, frames, flags, bufferList, framesOut, flagsOut)
}

// MonoAudioTapCallback returns the C function calling MonoAudioTap.
func MonoAudioTapCallback() uintptr { return monoAudioTapCBAddr() }

// RenderPCM is an output audio unit's render callback, on the audio render
// thread, set by internal/platform/apple.
var RenderPCM func(refCon uintptr, flags *uint32, stamp unsafe.Pointer, bus, frames uint32, data unsafe.Pointer) int32

//c0:callback conv=c target=renderPCM
type renderPCMCB func(refCon uintptr, flags *uint32, stamp unsafe.Pointer, bus, frames uint32, data unsafe.Pointer) int32

func renderPCM(refCon uintptr, flags *uint32, stamp unsafe.Pointer, bus, frames uint32, data unsafe.Pointer) int32 {
	return RenderPCM(refCon, flags, stamp, bus, frames, data)
}

// RenderPCMCallback returns the C function calling RenderPCM.
func RenderPCMCallback() uintptr { return renderPCMCBAddr() }

// PowerSourcesChanged hears IOKit's power source notifications, set by
// internal/platform/apple.
var PowerSourcesChanged func(context uintptr)

//c0:callback conv=c target=powerSourcesChanged
type powerSourcesChangedCB func(context uintptr)

func powerSourcesChanged(context uintptr) { PowerSourcesChanged(context) }

// PowerSourcesChangedCallback returns the C function calling PowerSourcesChanged.
func PowerSourcesChangedCallback() uintptr { return powerSourcesChangedCBAddr() }

// UncaughtException is Foundation's uncaught exception handler, set by
// internal/platform/apple.
var UncaughtException func(exception objc.ID)

//c0:callback conv=c target=uncaughtException
type uncaughtExceptionCB func(exception objc.ID)

func uncaughtException(exception objc.ID) { UncaughtException(exception) }

// UncaughtExceptionCallback returns the C function calling UncaughtException.
func UncaughtExceptionCallback() uintptr { return uncaughtExceptionCBAddr() }

// BonjourRegistered is DNSServiceRegister's reply, set by
// internal/platform/apple.
var BonjourRegistered func(ref uintptr, flags uint32, status int32, name, typ, domain *byte, context uintptr)

//c0:callback conv=c target=bonjourRegistered
type bonjourRegisteredCB func(ref uintptr, flags uint32, status int32, name, typ, domain *byte, context uintptr)

func bonjourRegistered(ref uintptr, flags uint32, status int32, name, typ, domain *byte, context uintptr) {
	BonjourRegistered(ref, flags, status, name, typ, domain, context)
}

// BonjourRegisteredCallback returns the C function calling BonjourRegistered.
func BonjourRegisteredCallback() uintptr { return bonjourRegisteredCBAddr() }

// BonjourBrowsed is DNSServiceBrowse's reply, set by
// internal/platform/apple.
var BonjourBrowsed func(ref uintptr, flags, index uint32, status int32, name, typ, domain *byte, context uintptr)

//c0:callback conv=c target=bonjourBrowsed
type bonjourBrowsedCB func(ref uintptr, flags, index uint32, status int32, name, typ, domain *byte, context uintptr)

func bonjourBrowsed(ref uintptr, flags, index uint32, status int32, name, typ, domain *byte, context uintptr) {
	BonjourBrowsed(ref, flags, index, status, name, typ, domain, context)
}

// BonjourBrowsedCallback returns the C function calling BonjourBrowsed.
func BonjourBrowsedCallback() uintptr { return bonjourBrowsedCBAddr() }

// BonjourResolved is DNSServiceResolve's reply, set by
// internal/platform/apple.
var BonjourResolved func(ref uintptr, flags, index uint32, status int32, fullName, host *byte, port, txtLen uint16, txt *byte, context uintptr)

//c0:callback conv=c target=bonjourResolved
type bonjourResolvedCB func(ref uintptr, flags, index uint32, status int32, fullName, host *byte, port, txtLen uint16, txt *byte, context uintptr)

func bonjourResolved(ref uintptr, flags, index uint32, status int32, fullName, host *byte, port, txtLen uint16, txt *byte, context uintptr) {
	BonjourResolved(ref, flags, index, status, fullName, host, port, txtLen, txt, context)
}

// BonjourResolvedCallback returns the C function calling BonjourResolved.
func BonjourResolvedCallback() uintptr { return bonjourResolvedCBAddr() }

// ProbeRegistered is the local network probe's DNSServiceRegister reply, set
// by internal/platform/apple.
var ProbeRegistered func(ref uintptr, flags uint32, status int32, name, typ, domain *byte, context uintptr)

//c0:callback conv=c target=probeRegistered
type probeRegisteredCB func(ref uintptr, flags uint32, status int32, name, typ, domain *byte, context uintptr)

func probeRegistered(ref uintptr, flags uint32, status int32, name, typ, domain *byte, context uintptr) {
	ProbeRegistered(ref, flags, status, name, typ, domain, context)
}

// ProbeRegisteredCallback returns the C function calling ProbeRegistered.
func ProbeRegisteredCallback() uintptr { return probeRegisteredCBAddr() }

// ProbeBrowsed is the local network probe's DNSServiceBrowse reply, set by
// internal/platform/apple.
var ProbeBrowsed func(ref uintptr, flags, index uint32, status int32, name, typ, domain *byte, context uintptr)

//c0:callback conv=c target=probeBrowsed
type probeBrowsedCB func(ref uintptr, flags, index uint32, status int32, name, typ, domain *byte, context uintptr)

func probeBrowsed(ref uintptr, flags, index uint32, status int32, name, typ, domain *byte, context uintptr) {
	ProbeBrowsed(ref, flags, index, status, name, typ, domain, context)
}

// ProbeBrowsedCallback returns the C function calling ProbeBrowsed.
func ProbeBrowsedCallback() uintptr { return probeBrowsedCBAddr() }

// MemoryPressure is a memory pressure dispatch source's event handler, set
// by internal/platform/apple.
var MemoryPressure func(context uintptr)

//c0:callback conv=c target=memoryPressure
type memoryPressureCB func(context uintptr)

func memoryPressure(context uintptr) { MemoryPressure(context) }

// MemoryPressureCallback returns the C function calling MemoryPressure.
func MemoryPressureCallback() uintptr { return memoryPressureCBAddr() }

// MemoryPressureCancel is a memory pressure dispatch source's cancel
// handler, set by internal/platform/apple.
var MemoryPressureCancel func(context uintptr)

//c0:callback conv=c target=memoryPressureCancel
type memoryPressureCancelCB func(context uintptr)

func memoryPressureCancel(context uintptr) { MemoryPressureCancel(context) }

// MemoryPressureCancelCallback returns the C function calling MemoryPressureCancel.
func MemoryPressureCancelCallback() uintptr { return memoryPressureCancelCBAddr() }

// DarwinNotification is a CFNotificationCenter observer's callback, set by
// internal/platform/shareinbox.
var DarwinNotification func(center, observer uintptr, name objc.ID, object, userInfo uintptr)

//c0:callback conv=c target=darwinNotification
type darwinNotificationCB func(center, observer uintptr, name objc.ID, object, userInfo uintptr)

func darwinNotification(center, observer uintptr, name objc.ID, object, userInfo uintptr) {
	DarwinNotification(center, observer, name, object, userInfo)
}

// DarwinNotificationCallback returns the C function calling DarwinNotification.
func DarwinNotificationCallback() uintptr { return darwinNotificationCBAddr() }

// VoiceRender is the voice processing unit's render callback, on the audio render thread, set by package audio/voice.
var VoiceRender func(refCon uintptr, flags *uint32, stamp unsafe.Pointer, bus uint32, frames uint32, data unsafe.Pointer) int32

//c0:callback conv=c target=voiceRender
type voiceRenderCB func(refCon uintptr, flags *uint32, stamp unsafe.Pointer, bus uint32, frames uint32, data unsafe.Pointer) int32

func voiceRender(refCon uintptr, flags *uint32, stamp unsafe.Pointer, bus uint32, frames uint32, data unsafe.Pointer) int32 {
	return VoiceRender(refCon, flags, stamp, bus, frames, data)
}

// VoiceRenderCallback returns the C function calling VoiceRender.
func VoiceRenderCallback() uintptr { return voiceRenderCBAddr() }

// VoiceInput is the voice processing unit's input callback, on the audio render thread, set by package audio/voice.
var VoiceInput func(refCon uintptr, flags *uint32, stamp unsafe.Pointer, bus uint32, frames uint32, data unsafe.Pointer) int32

//c0:callback conv=c target=voiceInput
type voiceInputCB func(refCon uintptr, flags *uint32, stamp unsafe.Pointer, bus uint32, frames uint32, data unsafe.Pointer) int32

func voiceInput(refCon uintptr, flags *uint32, stamp unsafe.Pointer, bus uint32, frames uint32, data unsafe.Pointer) int32 {
	return VoiceInput(refCon, flags, stamp, bus, frames, data)
}

// VoiceInputCallback returns the C function calling VoiceInput.
func VoiceInputCallback() uintptr { return voiceInputCBAddr() }

// MicrophoneInput is an input audio queue's callback, set by package microphone.
var MicrophoneInput func(user uintptr, queue uintptr, buffer unsafe.Pointer, start uintptr, packets uint32, descriptions uintptr)

//c0:callback conv=c target=microphoneInput
type microphoneInputCB func(user uintptr, queue uintptr, buffer unsafe.Pointer, start uintptr, packets uint32, descriptions uintptr)

func microphoneInput(user uintptr, queue uintptr, buffer unsafe.Pointer, start uintptr, packets uint32, descriptions uintptr) {
	MicrophoneInput(user, queue, buffer, start, packets, descriptions)
}

// MicrophoneInputCallback returns the C function calling MicrophoneInput.
func MicrophoneInputCallback() uintptr { return microphoneInputCBAddr() }
