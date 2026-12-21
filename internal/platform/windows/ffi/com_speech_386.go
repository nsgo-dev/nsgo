//go:build windows

package ffi

import (
	"unsafe"
)

func AsyncInfoErrorCodeSlot(self uintptr, errorCode *int32) uintptr {
	return comCall(self, 8, uintptr(unsafe.Pointer(errorCode)))
}

func ClosableCloseSlot(self uintptr) {
	comCall(self, 6)
}

func CompilationStatusSlot(self uintptr, value *int32) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(value)))
}

func ContinuousAddCompleted(self uintptr, handler uintptr, token unsafe.Pointer) uintptr {
	return comCall(self, 14, handler, uintptr(token))
}

func ContinuousAddResult(self uintptr, handler uintptr, token unsafe.Pointer) uintptr {
	return comCall(self, 16, handler, uintptr(token))
}

func ContinuousCancelAsync(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 11, uintptr(value))
}

func ContinuousCompletedStatusSlot(self uintptr, value *int32) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(value)))
}

func ContinuousRemoveCompleted(self uintptr, token uint64) {
	comCall(self, 15, uintptr(uint32(token)), uintptr(token>>32))
}

func ContinuousRemoveResult(self uintptr, token uint64) {
	comCall(self, 17, uintptr(uint32(token)), uintptr(token>>32))
}

func ContinuousResultArgsSlot(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(value))
}

func ContinuousStartAsync(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(value))
}

func ContinuousStopAsync(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 10, uintptr(value))
}

func HypothesisArgsHypothesisSlot(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(value))
}

func LanguageFactoryCreate(self uintptr, language uintptr, recognizer unsafe.Pointer) uintptr {
	return comCall(self, 6, language, uintptr(recognizer))
}

func ResultStatusSlot(self uintptr, value *int32) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(value)))
}

func Speech2AddHypothesis(self uintptr, handler uintptr, token unsafe.Pointer) uintptr {
	return comCall(self, 9, handler, uintptr(token))
}

func Speech2ContinuousSession(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(value))
}

func Speech2RemoveHypothesis(self uintptr, token uint64) {
	comCall(self, 10, uintptr(uint32(token)), uintptr(token>>32))
}

func SpeechCompileConstraintsAsync(self uintptr, allow unsafe.Pointer) uintptr {
	return comCall(self, 10, uintptr(allow))
}

func SpeechFactoryCreate(self uintptr, language uintptr, recognizer unsafe.Pointer) uintptr {
	return comCall(self, 6, language, uintptr(recognizer))
}

func SpeechStaticsSupportedTopic(self uintptr, languages unsafe.Pointer) uintptr {
	return comCall(self, 7, uintptr(languages))
}
