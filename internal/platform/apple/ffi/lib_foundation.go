//go:build darwin

package ffi

// Foundation's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type foundationCalls interface {
	//c0:fn symNSGetUncaughtExceptionHandler
	NSGetUncaughtExceptionHandler() uintptr
	//c0:fn symNSSetUncaughtExceptionHandler
	NSSetUncaughtExceptionHandler(handler uintptr)
}

var (
	symNSGetUncaughtExceptionHandler uintptr
	symNSSetUncaughtExceptionHandler uintptr
)

func init() {
	foundationLib.bind(&symNSGetUncaughtExceptionHandler, "NSGetUncaughtExceptionHandler")
	foundationLib.bind(&symNSSetUncaughtExceptionHandler, "NSSetUncaughtExceptionHandler")
}
