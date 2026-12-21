//go:build windows

package ffi

import (
	"unsafe"
)

func XAudio2Create(ppXAudio2 unsafe.Pointer, flags uintptr, xAudio2Processor uintptr) uintptr {
	r, _, _ := ProcXAudio2Create.Call(uintptr(ppXAudio2), flags, xAudio2Processor)
	return r
}

func XAudio2CreateWithVersionInfo(ppXAudio2 unsafe.Pointer, flags uintptr, xAudio2Processor uintptr, ntddiVersion uintptr) uintptr {
	r, _, _ := ProcXAudio2CreateWithVersionInfo.Call(uintptr(ppXAudio2), flags, xAudio2Processor, ntddiVersion)
	return r
}
