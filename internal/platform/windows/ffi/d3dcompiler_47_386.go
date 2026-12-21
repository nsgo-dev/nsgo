//go:build windows

package ffi

import (
	"unsafe"
)

func D3DCompile(pSrcData *byte, srcDataSize uintptr, pSourceName *byte, pDefines uintptr, pInclude uintptr, pEntrypoint *byte, pTarget *byte, flags1 uintptr, flags2 uintptr, ppCode unsafe.Pointer, ppErrorMsgs unsafe.Pointer) uintptr {
	r, _, _ := ProcD3DCompile.Call(uintptr(unsafe.Pointer(pSrcData)), srcDataSize, uintptr(unsafe.Pointer(pSourceName)), pDefines, pInclude, uintptr(unsafe.Pointer(pEntrypoint)), uintptr(unsafe.Pointer(pTarget)), flags1, flags2, uintptr(ppCode), uintptr(ppErrorMsgs))
	return r
}
