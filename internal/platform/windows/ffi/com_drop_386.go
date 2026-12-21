//go:build windows

package ffi

import (
	"unsafe"
)

func DataGetData(self uintptr, pformatetcIn unsafe.Pointer, pmedium unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(pformatetcIn), uintptr(pmedium))
}

func DataQueryGetData(self uintptr, pformatetc unsafe.Pointer) uintptr {
	return comCall(self, 5, uintptr(pformatetc))
}
