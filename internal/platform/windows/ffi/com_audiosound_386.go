//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func XACreateMasterVoice(self uintptr, ppMasteringVoice unsafe.Pointer, inputChannels uintptr, inputSampleRate uintptr, flags uintptr, szDeviceId uintptr, pEffectChain uintptr, streamCategory uintptr) uintptr {
	return comCall(self, 7, uintptr(ppMasteringVoice), inputChannels, inputSampleRate, flags, szDeviceId, pEffectChain, streamCategory)
}

func XACreateSourceVoice(self uintptr, ppSourceVoice unsafe.Pointer, pSourceFormat unsafe.Pointer, flags uintptr, maxFrequencyRatio float32, pCallback uintptr, pSendList uintptr, pEffectChain uintptr) uintptr {
	return comCall(self, 5, uintptr(ppSourceVoice), uintptr(pSourceFormat), flags, uintptr(math.Float32bits(maxFrequencyRatio)), pCallback, pSendList, pEffectChain)
}

func XAVoiceDestroy(self uintptr) {
	comCall(self, 18)
}

func XAVoiceDetails(self uintptr, pVoiceDetails unsafe.Pointer) {
	comCall(self, 0, uintptr(pVoiceDetails))
}

func XAVoiceGetMatrix(self uintptr, pDestinationVoice uintptr, sourceChannels uintptr, destinationChannels uintptr, pLevelMatrix *float32) {
	comCall(self, 17, pDestinationVoice, sourceChannels, destinationChannels, uintptr(unsafe.Pointer(pLevelMatrix)))
}

func XAVoiceRate(self uintptr, ratio float32, operationSet uintptr) uintptr {
	return comCall(self, 26, uintptr(math.Float32bits(ratio)), operationSet)
}

func XAVoiceSetMatrix(self uintptr, pDestinationVoice uintptr, sourceChannels uintptr, destinationChannels uintptr, pLevelMatrix *float32, operationSet uintptr) uintptr {
	return comCall(self, 16, pDestinationVoice, sourceChannels, destinationChannels, uintptr(unsafe.Pointer(pLevelMatrix)), operationSet)
}

func XAVoiceStart(self uintptr, flags uintptr, operationSet uintptr) uintptr {
	return comCall(self, 19, flags, operationSet)
}

func XAVoiceState(self uintptr, pVoiceState unsafe.Pointer, flags uintptr) {
	comCall(self, 25, uintptr(pVoiceState), flags)
}

func XAVoiceStop(self uintptr, flags uintptr, operationSet uintptr) uintptr {
	return comCall(self, 20, flags, operationSet)
}

func XAVoiceSubmit(self uintptr, pBuffer unsafe.Pointer, pBufferWMA uintptr) uintptr {
	return comCall(self, 21, uintptr(pBuffer), pBufferWMA)
}

func XAVoiceVolume(self uintptr, volume float32, operationSet uintptr) uintptr {
	return comCall(self, 12, uintptr(math.Float32bits(volume)), operationSet)
}
