//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// slotCalls call COM methods a helper reaches by a slot it is given, such as WebView2's getters and event subscriptions, through the method's address (comObject.method), as Windows' C and COM conventions differ only in returning structs, which none of these do. They reenter, as what each method does is not known.
//
//c0:c
type slotCalls interface {
	SlotOut(fn uintptr, self uintptr, out unsafe.Pointer) uintptr
	SlotWord(fn uintptr, self uintptr, v uintptr) uintptr
	SlotFloat(fn uintptr, self uintptr, v float32) uintptr
	SlotPoint(fn uintptr, self uintptr, p Point) uintptr
	SlotUint64(fn uintptr, self uintptr, v uint64) uintptr
	SlotWordOut(fn uintptr, self uintptr, v uintptr, out unsafe.Pointer) uintptr
}
