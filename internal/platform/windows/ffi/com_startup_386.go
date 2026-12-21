//go:build windows

package ffi

import (
	"unsafe"
)

func StartupDisable(self uintptr) uintptr {
	return comCall(self, 7)
}

func StartupGetAsync(self uintptr, id uintptr, op unsafe.Pointer) uintptr {
	return comCall(self, 7, id, uintptr(op))
}

func StartupRequestEnable(self uintptr, op unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(op))
}

func StartupState(self uintptr, state *int32) uintptr {
	return comCall(self, 8, uintptr(unsafe.Pointer(state)))
}

func AppInstanceStaticsGetActivatedEventArgs(self uintptr, args unsafe.Pointer) uintptr {
	return comCall(self, 7, uintptr(args))
}

func ActivatedEventArgsKind(self uintptr, kind unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(kind))
}
