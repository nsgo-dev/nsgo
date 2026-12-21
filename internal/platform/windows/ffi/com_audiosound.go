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
	XACreateMasterVoice(self uintptr, ppMasteringVoice unsafe.Pointer, inputChannels uintptr, inputSampleRate uintptr, flags uintptr, szDeviceId uintptr, pEffectChain uintptr, streamCategory uintptr) uintptr
	//c0:slot 5
	XACreateSourceVoice(self uintptr, ppSourceVoice unsafe.Pointer, pSourceFormat unsafe.Pointer, flags uintptr, maxFrequencyRatio float32, pCallback uintptr, pSendList uintptr, pEffectChain uintptr) uintptr
	//c0:slot 18
	XAVoiceDestroy(self uintptr)
	//c0:slot 0
	XAVoiceDetails(self uintptr, pVoiceDetails unsafe.Pointer)
	//c0:slot 17
	XAVoiceGetMatrix(self uintptr, pDestinationVoice uintptr, sourceChannels uintptr, destinationChannels uintptr, pLevelMatrix *float32)
	//c0:slot 26
	XAVoiceRate(self uintptr, ratio float32, operationSet uintptr) uintptr
	//c0:slot 16
	XAVoiceSetMatrix(self uintptr, pDestinationVoice uintptr, sourceChannels uintptr, destinationChannels uintptr, pLevelMatrix *float32, operationSet uintptr) uintptr
	//c0:slot 19
	XAVoiceStart(self uintptr, flags uintptr, operationSet uintptr) uintptr
	//c0:slot 25
	XAVoiceState(self uintptr, pVoiceState unsafe.Pointer, flags uintptr)
	//c0:slot 20
	XAVoiceStop(self uintptr, flags uintptr, operationSet uintptr) uintptr
	//c0:slot 21
	XAVoiceSubmit(self uintptr, pBuffer unsafe.Pointer, pBufferWMA uintptr) uintptr
	//c0:slot 12
	XAVoiceVolume(self uintptr, volume float32, operationSet uintptr) uintptr
}
