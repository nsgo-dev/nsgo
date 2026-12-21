//go:build windows && (amd64 || arm64)

package ffi

import "syscall"

var (
	modKernel32            = syscall.NewLazyDLL("kernel32.dll")
	procLoadLibraryExW     = modKernel32.NewProc("LoadLibraryExW")
	procGetCurrentThreadId = modKernel32.NewProc("GetCurrentThreadId")
)

// LoadLibraryExW reenters, as the library's DllMain runs on the calling
// goroutine. Its last error is returned after its result.
//
//c0:c errno
type kernel32Calls interface {
	//c0:fn procLoadLibraryExW.Addr()
	LoadLibraryExW(lpLibFileName *uint16, hFile uintptr, dwFlags uint32) uintptr
}

// GetCurrentThreadId reads the calling thread's ID and calls nothing.
//
//c0:c noreenter
type kernel32Leaves interface {
	//c0:fn procGetCurrentThreadId.Addr()
	GetCurrentThreadId() uint32
}
