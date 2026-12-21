//go:build windows

package ffi

func DragLeave(self uintptr) {
	comCall(self, 5)
}
