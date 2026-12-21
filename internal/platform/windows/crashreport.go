//go:build windows

package windows

import (
	"fmt"
	"structs"
	"sync/atomic"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

type exceptionRecord struct {
	_             structs.HostLayout
	Code          uint32
	Flags         uint32
	Next, Address uintptr
}

type exceptionPointers struct {
	_       structs.HostLayout
	Record  *exceptionRecord
	Context uintptr
}

// CaptureUnhandledExceptions saves SEH exceptions reaching Windows' top
// level filter, then passes control to the previous filter or to Windows.
func CaptureUnhandledExceptions(record func(string)) func() {
	var previous atomic.Uintptr
	filter := ffi.UnhandledExceptionFilter(func(pointers unsafe.Pointer) uintptr {
		if p := (*exceptionPointers)(pointers); p != nil && p.Record != nil {
			record(fmt.Sprintf("Unhandled exception 0x%08X at 0x%X\n", p.Record.Code, p.Record.Address))
		}
		if prev := previous.Load(); prev != 0 {
			return ffi.CallExceptionFilter(prev, pointers)
		}
		return 0 // EXCEPTION_CONTINUE_SEARCH
	})
	prev := ffi.SetUnhandledExceptionFilter(filter)
	if prev == filter {
		// A capture still in place: the filter is one callback, which now
		// records through this one.
		prev = 0
	}
	previous.Store(prev)
	return func() {
		if current := ffi.SetUnhandledExceptionFilter(prev); current != filter {
			ffi.SetUnhandledExceptionFilter(current)
		}
	}
}
