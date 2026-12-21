//go:build darwin && !ios

package nativeext

import "github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"

// callNative calls fn, an extension's function, through c0. It reenters,
// as an extension may call the host back on the calling goroutine.
//
//go:uintptrescapes
func callNative(fn uintptr, args ...uintptr) uintptr { return ffi.Call(fn, args...) }

// Each hook is set once, before its callback's address reaches an extension.

func logCallback(fn func(host, level, msg, n uintptr) uintptr) uintptr {
	ffi.NativeExtLog = fn
	return ffi.NativeExtLogCallback()
}

func postEngineCallback(fn func(host, task, data, outID uintptr) uintptr) uintptr {
	ffi.NativeExtPostEngine = fn
	return ffi.NativeExtPostEngineCallback()
}

func cancelTaskCallback(fn func(host, id uintptr) uintptr) uintptr {
	ffi.NativeExtCancelTask = fn
	return ffi.NativeExtCancelTaskCallback()
}

func invokeHostCallback(fn func(host, request uintptr) uintptr) uintptr {
	ffi.NativeExtInvokeHost = fn
	return ffi.NativeExtInvokeHostCallback()
}

func createResourceCallback(fn func(host, kind, release, data, outHandle uintptr) uintptr) uintptr {
	ffi.NativeExtCreateResource = fn
	return ffi.NativeExtCreateResourceCallback()
}

func releaseHandleCallback(fn func(host, handle uintptr) uintptr) uintptr {
	ffi.NativeExtReleaseHandle = fn
	return ffi.NativeExtReleaseHandleCallback()
}
