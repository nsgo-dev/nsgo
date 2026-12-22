//go:build windows

package ffi

import (
	"unsafe"
)

func CreateDispatcherQueueController(options unsafe.Pointer, dispatcherQueueController unsafe.Pointer) uintptr {
	r, _, _ := ProcCreateDispatcherQueueController.Call(uintptr(options), uintptr(dispatcherQueueController))
	return r
}
