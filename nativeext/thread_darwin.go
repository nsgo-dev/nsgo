//go:build darwin && !ios

package nativeext

import "github.com/nsgo-dev/nsgo/nativeext/internal/ffi"

func currentThreadID() uint64 { return uint64(ffi.PthreadSelf()) }
