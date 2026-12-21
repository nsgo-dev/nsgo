//go:build windows && (amd64 || arm64)

package ffi

// The COM methods of look.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type lookMethods interface {
	//c0:slot 4
	TaskbarAddTab(self uintptr, hwnd uintptr)
	//c0:slot 5
	TaskbarDeleteTab(self uintptr, hwnd uintptr)
}
