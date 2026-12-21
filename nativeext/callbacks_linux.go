//go:build linux && !android && (amd64 || arm64)

package nativeext

import "github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"

// callNative calls fn, an extension's function, through c0. It reenters,
// as an extension may call the host back on the calling goroutine.
//
//go:uintptrescapes
func callNative(fn uintptr, args ...uintptr) uintptr { return ffi.Call(fn, args...) }

var (
	logCallback            = ffi.NativeExtLog
	postEngineCallback     = ffi.NativeExtPostEngine
	cancelTaskCallback     = ffi.NativeExtCancelTask
	invokeHostCallback     = ffi.NativeExtInvokeHost
	createResourceCallback = ffi.NativeExtCreateResource
	releaseHandleCallback  = ffi.NativeExtReleaseHandle
)
