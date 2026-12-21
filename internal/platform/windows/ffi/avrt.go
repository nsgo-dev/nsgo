//go:build windows && (amd64 || arm64)

package ffi

// The functions of avrt.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type avrtCalls interface {
	//c0:fn ProcAvRevertMmThreadCharacteristics.Addr()
	AvRevertMmThreadCharacteristics(avrtHandle uintptr)
	//c0:fn ProcAvSetMmThreadCharacteristicsW.Addr()
	AvSetMmThreadCharacteristicsW(taskName *uint16, taskIndex *uint32) uintptr
}
