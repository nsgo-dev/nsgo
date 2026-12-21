//go:build windows

package ffi

import (
	"unsafe"
)

func CompositionEndComposition(self uintptr, ecWrite uintptr) uintptr {
	return comCall(self, 6, ecWrite)
}

func CompositionGetRange(self uintptr, ppRange unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(ppRange))
}

func ContextGetActiveView(self uintptr, ppView unsafe.Pointer) uintptr {
	return comCall(self, 9, uintptr(ppView))
}

func ContextRequestEditSession(self uintptr, tid uintptr, pes unsafe.Pointer, dwFlags uintptr, phrSession *uintptr) uintptr {
	return comCall(self, 3, tid, uintptr(pes), dwFlags, uintptr(unsafe.Pointer(phrSession)))
}

func ContextStartComposition(self uintptr, ecWrite uintptr, pCompositionRange uintptr, pSink unsafe.Pointer, ppComposition unsafe.Pointer) uintptr {
	return comCall(self, 3, ecWrite, pCompositionRange, uintptr(pSink), uintptr(ppComposition))
}

func ContextViewGetTextExt(self uintptr, ec uintptr, pRange uintptr, prc unsafe.Pointer, pfClipped *int32) uintptr {
	return comCall(self, 4, ec, pRange, uintptr(prc), uintptr(unsafe.Pointer(pfClipped)))
}

func RangeSetText(self uintptr, ec uintptr, dwFlags uintptr, pchText *uint16, cch uintptr) uintptr {
	return comCall(self, 4, ec, dwFlags, uintptr(unsafe.Pointer(pchText)), cch)
}

func ThreadMgrActivate(self uintptr, ptid *uint32) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(ptid)))
}

func ThreadMgrDeactivate(self uintptr) {
	comCall(self, 4)
}
