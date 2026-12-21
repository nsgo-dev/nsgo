//go:build windows

package windows

import (
	"syscall"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

// cptr passes p, a pointer to memory outside Go's heap held as a word,
// where a declaration takes a pointer.
func cptr(p uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&p)) }

// lastError returns a result and the last error a declaration with errno
// returned after it, as LazyProc.Call did.
func lastError(r, errno uintptr) (uintptr, error) { return r, syscall.Errno(errno) }

// ffiPoint passes p by value.
func ffiPoint(p point) ffi.Point { return ffi.Point{X: p.X, Y: p.Y} }

// ffiRect passes r by value.
func ffiRect(r rect) ffi.Rect {
	return ffi.Rect{Left: r.Left, Top: r.Top, Right: r.Right, Bottom: r.Bottom}
}
