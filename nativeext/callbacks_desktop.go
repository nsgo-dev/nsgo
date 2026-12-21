//go:build (darwin && !ios) || (linux && !android && (amd64 || arm64)) || (windows && (amd64 || arm64))

package nativeext

import "github.com/nsgo-dev/nsgo/nativeext/internal/ffi"

// callNative calls fn, an extension's function, through c0. It reenters,
// as an extension may call the host back on the calling goroutine.
//
//go:uintptrescapes
func callNative(fn uintptr, args ...uintptr) uintptr { return ffi.Call(fn, args...) }

// Each entry's function is set once, before its address reaches an
// extension.
var (
	logCallback            = ffi.Log
	postEngineCallback     = ffi.PostEngine
	cancelTaskCallback     = ffi.CancelTask
	invokeHostCallback     = ffi.InvokeHost
	createResourceCallback = ffi.CreateResource
	releaseHandleCallback  = ffi.ReleaseHandle
)
