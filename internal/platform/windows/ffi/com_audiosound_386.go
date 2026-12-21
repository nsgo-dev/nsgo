//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func XACreateMasterVoice(self uintptr, master unsafe.Pointer, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr, a5 uintptr, xaGameEffects uintptr) uintptr {
	return comCall(self, 7, uintptr(master), a1, a2, a3, a4, a5, xaGameEffects)
}

func XACreateSourceVoice(self uintptr, voice unsafe.Pointer, wave unsafe.Pointer, a2 uintptr, a3 float32, a4 uintptr, a5 uintptr, a6 uintptr) uintptr {
	return comCall(self, 5, uintptr(voice), uintptr(wave), a2, uintptr(math.Float32bits(a3)), a4, a5, a6)
}

func XAVoiceDestroy(self uintptr) {
	comCall(self, 18)
}

func XAVoiceDetails(self uintptr, details unsafe.Pointer) {
	comCall(self, 0, uintptr(details))
}

func XAVoiceGetMatrix(self uintptr, a0 uintptr, channels uintptr, channels2 uintptr, levels *float32) {
	comCall(self, 17, a0, channels, channels2, uintptr(unsafe.Pointer(levels)))
}

func XAVoiceRate(self uintptr, rate float32, a1 uintptr) uintptr {
	return comCall(self, 26, uintptr(math.Float32bits(rate)), a1)
}

func XAVoiceSetMatrix(self uintptr, a0 uintptr, in uintptr, channels uintptr, m *float32, a4 uintptr) uintptr {
	return comCall(self, 16, a0, in, channels, uintptr(unsafe.Pointer(m)), a4)
}

func XAVoiceStart(self uintptr, a0 uintptr, a1 uintptr) uintptr {
	return comCall(self, 19, a0, a1)
}

func XAVoiceState(self uintptr, state unsafe.Pointer, xaNoSamplesPlayed uintptr) {
	comCall(self, 25, uintptr(state), xaNoSamplesPlayed)
}

func XAVoiceStop(self uintptr, a0 uintptr, a1 uintptr) uintptr {
	return comCall(self, 20, a0, a1)
}

func XAVoiceSubmit(self uintptr, buffer unsafe.Pointer, a1 uintptr) uintptr {
	return comCall(self, 21, uintptr(buffer), a1)
}

func XAVoiceVolume(self uintptr, volume float32, a1 uintptr) uintptr {
	return comCall(self, 12, uintptr(math.Float32bits(volume)), a1)
}
