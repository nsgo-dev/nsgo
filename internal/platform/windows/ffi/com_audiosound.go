//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of audiosound.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type audiosoundMethods interface {
	//c0:slot 7
	XACreateMasterVoice(self uintptr, master unsafe.Pointer, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr, a5 uintptr, xaGameEffects uintptr) uintptr
	//c0:slot 5
	XACreateSourceVoice(self uintptr, voice unsafe.Pointer, wave unsafe.Pointer, a2 uintptr, a3 float32, a4 uintptr, a5 uintptr, a6 uintptr) uintptr
	//c0:slot 18
	XAVoiceDestroy(self uintptr)
	//c0:slot 0
	XAVoiceDetails(self uintptr, details unsafe.Pointer)
	//c0:slot 17
	XAVoiceGetMatrix(self uintptr, a0 uintptr, channels uintptr, channels2 uintptr, levels *float32)
	//c0:slot 26
	XAVoiceRate(self uintptr, rate float32, a1 uintptr) uintptr
	//c0:slot 16
	XAVoiceSetMatrix(self uintptr, a0 uintptr, in uintptr, channels uintptr, m *float32, a4 uintptr) uintptr
	//c0:slot 19
	XAVoiceStart(self uintptr, a0 uintptr, a1 uintptr) uintptr
	//c0:slot 25
	XAVoiceState(self uintptr, state unsafe.Pointer, xaNoSamplesPlayed uintptr)
	//c0:slot 20
	XAVoiceStop(self uintptr, a0 uintptr, a1 uintptr) uintptr
	//c0:slot 21
	XAVoiceSubmit(self uintptr, buffer unsafe.Pointer, a1 uintptr) uintptr
	//c0:slot 12
	XAVoiceVolume(self uintptr, volume float32, a1 uintptr) uintptr
}
