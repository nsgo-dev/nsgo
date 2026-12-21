//go:build windows

package windows

import (
	"runtime"

	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

// call calls method on o with words, for the tests to reach methods the
// backend declares no binding for or implements itself. Go pointers among
// args stay on the heap during the call.
//
//go:uintptrescapes
func (o *comObject) call(method int, args ...uintptr) uintptr {
	return ffi.Call(o.vtbl[method], append([]uintptr{o.ptr()}, args...)...)
}

// pointArgs returns a POINT by value as words: one on 64-bit targets, two
// on 386.
func pointArgs(x, y int32) []uintptr {
	if runtime.GOARCH == "386" {
		return []uintptr{uintptr(x), uintptr(y)}
	}
	return []uintptr{uintptr(uint64(uint32(x)) | uint64(uint32(y))<<32)}
}

// u64Args returns a 64-bit integer as words: one on 64-bit targets, two,
// low first, on 386.
func u64Args(v uint64) []uintptr {
	if runtime.GOARCH == "386" {
		return []uintptr{uintptr(uint32(v)), uintptr(v >> 32)}
	}
	return []uintptr{uintptr(v)}
}
