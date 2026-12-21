//go:build windows

package ffi

import (
	"unsafe"
)

func XAudio2Create(engine unsafe.Pointer, a1 uintptr, processor1 uintptr) uintptr {
	r, _, _ := ProcXAudio2Create.Call(uintptr(engine), a1, processor1)
	return r
}

func XAudio2CreateWithVersionInfo(engine unsafe.Pointer, a1 uintptr, a2 uintptr, ntddiWin10 uintptr) uintptr {
	r, _, _ := ProcXAudio2CreateWithVersionInfo.Call(uintptr(engine), a1, a2, ntddiWin10)
	return r
}
