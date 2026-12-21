//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of xaudio2_9.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type xaudio29Calls interface {
	//c0:fn ProcXAudio2Create.Addr()
	XAudio2Create(ppXAudio2 unsafe.Pointer, flags uintptr, xAudio2Processor uintptr) uintptr
	//c0:fn ProcXAudio2CreateWithVersionInfo.Addr()
	XAudio2CreateWithVersionInfo(ppXAudio2 unsafe.Pointer, flags uintptr, xAudio2Processor uintptr, ntddiVersion uintptr) uintptr
}
