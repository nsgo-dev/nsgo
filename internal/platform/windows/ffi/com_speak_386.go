//go:build windows

package ffi

import (
	"math"
	"unsafe"
)

func AsyncGetResults(self uintptr, results unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(results))
}

func AsyncPutCompleted(self uintptr, handler uintptr) uintptr {
	return comCall(self, 6, handler)
}

func MediaSourceFromStream(self uintptr, stream uintptr, contentType uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 11, stream, contentType, uintptr(result))
}

func OptionsPutAudioPitch(self uintptr, value float64) {
	comCall(self, 11, uintptr(uint32(math.Float64bits(value))), uintptr(math.Float64bits(value)>>32))
}

func OptionsPutSpeakingRate(self uintptr, value float64) {
	comCall(self, 9, uintptr(uint32(math.Float64bits(value))), uintptr(math.Float64bits(value)>>32))
}

func PlayerPause(self uintptr) {
	comCall(self, 46)
}

func PlayerPlay(self uintptr) uintptr {
	return comCall(self, 45)
}

func PlayerPutAutoPlay(self uintptr, value uintptr) {
	comCall(self, 7, value)
}

func PlayerSource2PutSource(self uintptr, value uintptr) uintptr {
	return comCall(self, 7, value)
}

func Synthesizer2Options(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(value))
}

func SynthesizerPutVoice(self uintptr, value uintptr) uintptr {
	return comCall(self, 8, value)
}

func SynthesizerToStream(self uintptr, text uintptr, operation unsafe.Pointer) uintptr {
	return comCall(self, 6, text, uintptr(operation))
}

func VoicesAll(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(value))
}

func VoicesDefault(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 7, uintptr(value))
}

func AsyncActionGetResults(self uintptr) uintptr {
	return comCall(self, 8)
}
