//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of comdlg32.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type comdlg32Calls interface {
	//c0:fn procCommDlgExtendedError.Addr()
	CommDlgExtendedError() uintptr
	//c0:fn procGetOpenFileNameW.Addr()
	GetOpenFileNameW(param0 unsafe.Pointer) uintptr
}
