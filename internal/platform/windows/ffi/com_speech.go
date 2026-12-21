//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of speech.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type speechMethods interface {
	//c0:slot 8
	AsyncInfoErrorCodeSlot(self uintptr, errHR *int32) uintptr
	//c0:slot 6
	ClosableCloseSlot(self uintptr)
	//c0:slot 6
	CompilationStatusSlot(self uintptr, compStatus *int32) uintptr
	//c0:slot 14
	ContinuousAddCompleted(self uintptr, doneHandler uintptr, doneTok unsafe.Pointer) uintptr
	//c0:slot 16
	ContinuousAddResult(self uintptr, resHandler uintptr, resTok unsafe.Pointer) uintptr
	//c0:slot 11
	ContinuousCancelAsync(self uintptr, cancelOp unsafe.Pointer) uintptr
	//c0:slot 6
	ContinuousCompletedStatusSlot(self uintptr, s *int32) uintptr
	//c0:slot 15
	ContinuousRemoveCompleted(self uintptr, value uint64)
	//c0:slot 17
	ContinuousRemoveResult(self uintptr, value uint64)
	//c0:slot 6
	ContinuousResultArgsSlot(self uintptr, result unsafe.Pointer) uintptr
	//c0:slot 8
	ContinuousStartAsync(self uintptr, startOp unsafe.Pointer) uintptr
	//c0:slot 10
	ContinuousStopAsync(self uintptr, stopOp unsafe.Pointer) uintptr
	//c0:slot 6
	HypothesisArgsHypothesisSlot(self uintptr, hypothesis unsafe.Pointer) uintptr
	//c0:slot 6
	LanguageFactoryCreate(self uintptr, h uintptr, lang unsafe.Pointer) uintptr
	//c0:slot 6
	ResultStatusSlot(self uintptr, status *int32) uintptr
	//c0:slot 9
	Speech2AddHypothesis(self uintptr, hyp uintptr, tok unsafe.Pointer) uintptr
	//c0:slot 6
	Speech2ContinuousSession(self uintptr, session unsafe.Pointer) uintptr
	//c0:slot 10
	Speech2RemoveHypothesis(self uintptr, value uint64)
	//c0:slot 10
	SpeechCompileConstraintsAsync(self uintptr, compileOp unsafe.Pointer) uintptr
	//c0:slot 6
	SpeechFactoryCreate(self uintptr, langObj uintptr, rec unsafe.Pointer) uintptr
	//c0:slot 7
	SpeechStaticsSupportedTopic(self uintptr, list unsafe.Pointer) uintptr
}
