//go:build windows

package ffi

import (
	"unsafe"
)

func CompositionEndComposition(self uintptr, ec uintptr) uintptr {
	return comCall(self, 6, ec)
}

func CompositionGetRange(self uintptr, rng unsafe.Pointer) uintptr {
	return comCall(self, 3, uintptr(rng))
}

func ContextGetActiveView(self uintptr, view unsafe.Pointer) uintptr {
	return comCall(self, 9, uintptr(view))
}

func ContextRequestEditSession(self uintptr, client uintptr, session unsafe.Pointer, tfESSyncReadWrite uintptr, hrSession *uintptr) uintptr {
	return comCall(self, 3, client, uintptr(session), tfESSyncReadWrite, uintptr(unsafe.Pointer(hrSession)))
}

func ContextStartComposition(self uintptr, ec uintptr, rng uintptr, sink unsafe.Pointer, composition unsafe.Pointer) uintptr {
	return comCall(self, 3, ec, rng, uintptr(sink), uintptr(composition))
}

func ContextViewGetTextExt(self uintptr, ec uintptr, rng uintptr, r unsafe.Pointer, clipped *int32) uintptr {
	return comCall(self, 4, ec, rng, uintptr(r), uintptr(unsafe.Pointer(clipped)))
}

func RangeSetText(self uintptr, ec uintptr, a1 uintptr, units *uint16, a3 uintptr) uintptr {
	return comCall(self, 4, ec, a1, uintptr(unsafe.Pointer(units)), a3)
}

func ThreadMgrActivate(self uintptr, client *uint32) uintptr {
	return comCall(self, 3, uintptr(unsafe.Pointer(client)))
}

func ThreadMgrDeactivate(self uintptr) {
	comCall(self, 4)
}
