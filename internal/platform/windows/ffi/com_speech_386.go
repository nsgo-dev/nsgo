//go:build windows

package ffi

import (
	"unsafe"
)

func AsyncInfoErrorCodeSlot(self uintptr, errHR *int32) uintptr {
	return comCall(self, 8, uintptr(unsafe.Pointer(errHR)))
}

func ClosableCloseSlot(self uintptr) {
	comCall(self, 6)
}

func CompilationStatusSlot(self uintptr, compStatus *int32) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(compStatus)))
}

func ContinuousAddCompleted(self uintptr, doneHandler uintptr, doneTok unsafe.Pointer) uintptr {
	return comCall(self, 14, doneHandler, uintptr(doneTok))
}

func ContinuousAddResult(self uintptr, resHandler uintptr, resTok unsafe.Pointer) uintptr {
	return comCall(self, 16, resHandler, uintptr(resTok))
}

func ContinuousCancelAsync(self uintptr, cancelOp unsafe.Pointer) uintptr {
	return comCall(self, 11, uintptr(cancelOp))
}

func ContinuousCompletedStatusSlot(self uintptr, s *int32) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(s)))
}

func ContinuousRemoveCompleted(self uintptr, value uint64) {
	comCall(self, 15, uintptr(uint32(value)), uintptr(value>>32))
}

func ContinuousRemoveResult(self uintptr, value uint64) {
	comCall(self, 17, uintptr(uint32(value)), uintptr(value>>32))
}

func ContinuousResultArgsSlot(self uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(result))
}

func ContinuousStartAsync(self uintptr, startOp unsafe.Pointer) uintptr {
	return comCall(self, 8, uintptr(startOp))
}

func ContinuousStopAsync(self uintptr, stopOp unsafe.Pointer) uintptr {
	return comCall(self, 10, uintptr(stopOp))
}

func HypothesisArgsHypothesisSlot(self uintptr, hypothesis unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(hypothesis))
}

func LanguageFactoryCreate(self uintptr, h uintptr, lang unsafe.Pointer) uintptr {
	return comCall(self, 6, h, uintptr(lang))
}

func ResultStatusSlot(self uintptr, status *int32) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(status)))
}

func Speech2AddHypothesis(self uintptr, hyp uintptr, tok unsafe.Pointer) uintptr {
	return comCall(self, 9, hyp, uintptr(tok))
}

func Speech2ContinuousSession(self uintptr, session unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(session))
}

func Speech2RemoveHypothesis(self uintptr, value uint64) {
	comCall(self, 10, uintptr(uint32(value)), uintptr(value>>32))
}

func SpeechCompileConstraintsAsync(self uintptr, compileOp unsafe.Pointer) uintptr {
	return comCall(self, 10, uintptr(compileOp))
}

func SpeechFactoryCreate(self uintptr, langObj uintptr, rec unsafe.Pointer) uintptr {
	return comCall(self, 6, langObj, uintptr(rec))
}

func SpeechStaticsSupportedTopic(self uintptr, list unsafe.Pointer) uintptr {
	return comCall(self, 7, uintptr(list))
}
