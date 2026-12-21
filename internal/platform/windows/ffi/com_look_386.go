//go:build windows

package ffi

func TaskbarAddTab(self uintptr, hwnd uintptr) {
	comCall(self, 4, hwnd)
}

func TaskbarDeleteTab(self uintptr, hwnd uintptr) {
	comCall(self, 5, hwnd)
}
