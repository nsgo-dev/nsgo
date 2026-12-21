//go:build darwin && !ios

package nativeext

import "github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"

func currentThreadID() uint64 {
	if !ffi.LoadSystem() {
		return 0
	}
	return uint64(ffi.PthreadSelf())
}
