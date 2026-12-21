//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of drop.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type dropMethods interface {
	//c0:slot 3
	DataGetData(self uintptr, pformatetcIn unsafe.Pointer, pmedium unsafe.Pointer) uintptr
	//c0:slot 5
	DataQueryGetData(self uintptr, pformatetc unsafe.Pointer) uintptr
}
