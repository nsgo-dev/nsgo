//go:build windows && (amd64 || arm64)

package nativeext

import (
	"fmt"
	"syscall"

	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

// Supported reports whether the current build target supports loading
// in-process desktop native extensions.
const Supported = true

const (
	loadLibrarySearchDLLLoadDir  = 0x00000100
	loadLibrarySearchDefaultDirs = 0x00001000
)

func openLibrary(path string) (uintptr, error) {
	wpath, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, fmt.Errorf("nativeext: invalid library path %s: %w", path, err)
	}
	r, errno := ffi.LoadLibraryExW(wpath, 0, loadLibrarySearchDLLLoadDir|loadLibrarySearchDefaultDirs)
	if r == 0 {
		return 0, fmt.Errorf("nativeext: LoadLibraryExW %s: %w", path, syscall.Errno(errno))
	}
	return r, nil
}

func lookupSymbol(lib uintptr, name string) (uintptr, error) {
	sym, err := syscall.GetProcAddress(syscall.Handle(lib), name)
	if err != nil {
		return 0, fmt.Errorf("nativeext: GetProcAddress %s: %w", name, ErrNotFound)
	}
	return sym, nil
}

func closeLibrary(lib uintptr) error {
	if lib == 0 {
		return nil
	}
	return syscall.FreeLibrary(syscall.Handle(lib))
}

func currentThreadID() uint64 {
	return uint64(ffi.GetCurrentThreadId())
}
