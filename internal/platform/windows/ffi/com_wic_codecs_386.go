//go:build windows

package ffi

import (
	"unsafe"
)

func EnumUnknownNext(self uintptr, celt uintptr, rgelt unsafe.Pointer, pceltFetched uintptr) uintptr {
	return comCall(self, 3, celt, uintptr(rgelt), pceltFetched)
}

func WICCodecMatchesMimeType(self uintptr, wzMimeType *uint16, pfMatches *int32) uintptr {
	return comCall(self, 22, uintptr(unsafe.Pointer(wzMimeType)), uintptr(unsafe.Pointer(pfMatches)))
}

func WICCreateComponentEnumerator(self uintptr, componentTypes uintptr, options uintptr, ppIEnumUnknown unsafe.Pointer) uintptr {
	return comCall(self, 23, componentTypes, options, uintptr(ppIEnumUnknown))
}
