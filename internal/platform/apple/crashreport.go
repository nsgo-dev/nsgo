//go:build darwin

package apple

import (
	"strings"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// CaptureUncaughtExceptions saves exceptions that reach Foundation's
// uncaught exception handler and chains to the previous handler.
func CaptureUncaughtExceptions(record func(string)) func() {
	ffi.LoadFoundation()
	previous := ffi.NSGetUncaughtExceptionHandler()
	handler := ffi.UncaughtExceptionCallback()
	// One C function serves every capture: a capture over another chains
	// to the earlier one's Go handler, as its previous C handler is this
	// same function.
	var chain func(objc.ID)
	if previous == handler {
		chain = ffi.UncaughtException
	} else if previous != 0 {
		chain = func(exception objc.ID) { ffi.Call(previous, uintptr(exception)) }
	}
	ffi.UncaughtException = func(exception objc.ID) {
		var trace strings.Builder
		trace.WriteString(GoString(ffi.GetID(exception, sel("name"))))
		trace.WriteString(": ")
		trace.WriteString(GoString(ffi.GetID(exception, sel("reason"))))
		trace.WriteByte('\n')
		stack := ffi.GetID(exception, sel("callStackSymbols"))
		for i := range ffi.GetUint(stack, selCount) {
			trace.WriteString(GoString(ffi.GetIDOfUint(stack, selObjectAtIndex, i)))
			trace.WriteByte('\n')
		}
		record(trace.String())
		if chain != nil {
			chain(exception)
		}
	}
	ffi.NSSetUncaughtExceptionHandler(handler)
	return func() {
		if ffi.NSGetUncaughtExceptionHandler() != handler {
			return
		}
		if previous == handler {
			ffi.UncaughtException = chain
		} else {
			ffi.NSSetUncaughtExceptionHandler(previous)
		}
	}
}
