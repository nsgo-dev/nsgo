//go:build windows

package ffi

import (
	"unsafe"
)

func StartupDisable(self uintptr) uintptr {
	return comCall(self, 7)
}

func StartupGetAsync(self uintptr, taskId uintptr, operation unsafe.Pointer) uintptr {
	return comCall(self, 7, taskId, uintptr(operation))
}

func StartupRequestEnable(self uintptr, fEnable unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(fEnable))
}

func StartupState(self uintptr, value *int32) uintptr {
	return comCall(self, 8, uintptr(unsafe.Pointer(value)))
}

func AppInstanceStaticsGetActivatedEventArgs(self uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 7, uintptr(result))
}

func ActivatedEventArgsKind(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(value))
}
