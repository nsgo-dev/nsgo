//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of d3dcompiler_47.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type d3dcompiler47Calls interface {
	//c0:fn ProcD3DCompile.Addr()
	D3DCompile(pSrcData *byte, srcDataSize uintptr, pSourceName *byte, pDefines uintptr, pInclude uintptr, pEntrypoint *byte, pTarget *byte, flags1 uintptr, flags2 uintptr, ppCode unsafe.Pointer, ppErrorMsgs unsafe.Pointer) uintptr
}
