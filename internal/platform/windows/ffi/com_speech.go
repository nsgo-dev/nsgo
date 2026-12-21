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
	AsyncInfoErrorCodeSlot(self uintptr, errorCode *int32) uintptr
	//c0:slot 6
	ClosableCloseSlot(self uintptr)
	//c0:slot 6
	CompilationStatusSlot(self uintptr, value *int32) uintptr
	//c0:slot 14
	ContinuousAddCompleted(self uintptr, handler uintptr, token unsafe.Pointer) uintptr
	//c0:slot 16
	ContinuousAddResult(self uintptr, handler uintptr, token unsafe.Pointer) uintptr
	//c0:slot 11
	ContinuousCancelAsync(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 6
	ContinuousCompletedStatusSlot(self uintptr, value *int32) uintptr
	//c0:slot 15
	ContinuousRemoveCompleted(self uintptr, token uint64)
	//c0:slot 17
	ContinuousRemoveResult(self uintptr, token uint64)
	//c0:slot 6
	ContinuousResultArgsSlot(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 8
	ContinuousStartAsync(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 10
	ContinuousStopAsync(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 6
	HypothesisArgsHypothesisSlot(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 6
	LanguageFactoryCreate(self uintptr, language uintptr, recognizer unsafe.Pointer) uintptr
	//c0:slot 6
	ResultStatusSlot(self uintptr, value *int32) uintptr
	//c0:slot 9
	Speech2AddHypothesis(self uintptr, handler uintptr, token unsafe.Pointer) uintptr
	//c0:slot 6
	Speech2ContinuousSession(self uintptr, value unsafe.Pointer) uintptr
	//c0:slot 10
	Speech2RemoveHypothesis(self uintptr, token uint64)
	//c0:slot 10
	SpeechCompileConstraintsAsync(self uintptr, allow unsafe.Pointer) uintptr
	//c0:slot 6
	SpeechFactoryCreate(self uintptr, language uintptr, recognizer unsafe.Pointer) uintptr
	//c0:slot 7
	SpeechStaticsSupportedTopic(self uintptr, languages unsafe.Pointer) uintptr
}
