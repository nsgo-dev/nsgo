//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// CreateDispatcherQueueController makes the thread's dispatcher queue, and runs no Go.
//
//c0:c noreenter
type coremessagingCalls interface {
	//c0:fn ProcCreateDispatcherQueueController.Addr()
	CreateDispatcherQueueController(options unsafe.Pointer, dispatcherQueueController unsafe.Pointer) uintptr
}
