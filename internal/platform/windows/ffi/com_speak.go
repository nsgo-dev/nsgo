//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of speak.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type speakMethods interface {
	//c0:slot 8
	AsyncActionGetResults(self uintptr) uintptr
	//c0:slot 8
	AsyncGetResults(self uintptr, results unsafe.Pointer) uintptr
	//c0:slot 6
	AsyncPutCompleted(self uintptr, handler uintptr) uintptr
	//c0:slot 11
	MediaSourceFromStream(self uintptr, stream uintptr, contentType uintptr, result unsafe.Pointer) uintptr
	//c0:slot 11
	OptionsPutAudioPitch(self uintptr, value float64)
	//c0:slot 9
	OptionsPutSpeakingRate(self uintptr, value float64)
	//c0:slot 46
	PlayerPause(self uintptr)
	//c0:slot 45
	PlayerPlay(self uintptr) uintptr
	//c0:slot 7
	PlayerPutAutoPlay(self uintptr, value uintptr)
	//c0:slot 7
	PlayerSource2PutSource(self uintptr, value uintptr) uintptr
	//c0:slot 6
	Synthesizer2Options(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 8
	SynthesizerPutVoice(self uintptr, value uintptr) uintptr
	//c0:slot 6
	SynthesizerToStream(self uintptr, text uintptr, operation unsafe.Pointer) uintptr
	//c0:slot 6
	VoicesAll(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 7
	VoicesDefault(self uintptr, value unsafe.Pointer) uintptr
}
