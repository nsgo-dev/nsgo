//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func AsyncGetResults(self uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(result))
}

func AsyncPutCompleted(self uintptr, completed uintptr) uintptr {
	return comCall(self, 6, completed)
}

func MediaSourceFromStream(self uintptr, ras uintptr, contentType uintptr, source unsafe.Pointer) uintptr {
	return comCall(self, 11, ras, contentType, uintptr(source))
}

func OptionsPutAudioPitch(self uintptr, a0 float64) {
	comCall(self, 11, uintptr(uint32(math.Float64bits(a0))), uintptr(math.Float64bits(a0)>>32))
}

func OptionsPutSpeakingRate(self uintptr, a0 float64) {
	comCall(self, 9, uintptr(uint32(math.Float64bits(a0))), uintptr(math.Float64bits(a0)>>32))
}

func PlayerPause(self uintptr) {
	comCall(self, 46)
}

func PlayerPlay(self uintptr) uintptr {
	return comCall(self, 45)
}

func PlayerPutAutoPlay(self uintptr, a0 uintptr) {
	comCall(self, 7, a0)
}

func PlayerSource2PutSource(self uintptr, playable uintptr) uintptr {
	return comCall(self, 7, playable)
}

func Synthesizer2Options(self uintptr, options unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(options))
}

func SynthesizerPutVoice(self uintptr, voice uintptr) uintptr {
	return comCall(self, 8, voice)
}

func SynthesizerToStream(self uintptr, text uintptr, op unsafe.Pointer) uintptr {
	return comCall(self, 6, text, uintptr(op))
}

func VoicesAll(self uintptr, all unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(all))
}

func VoicesDefault(self uintptr, def unsafe.Pointer) uintptr {
	return comCall(self, 7, uintptr(def))
}

func AsyncActionGetResults(self uintptr) uintptr {
	return comCall(self, 8)
}
