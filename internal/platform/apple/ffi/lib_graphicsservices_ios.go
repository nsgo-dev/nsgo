//go:build ios

package ffi

// GraphicsServices' functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type graphicsServicesCallsIos interface {
	//c0:fn symGSEventSetHardwareKeyboardAttached
	optGSEventSetHardwareKeyboardAttached(attached bool, layout uint32)
}

// HasGSEventSetHardwareKeyboardAttached reports whether GSEventSetHardwareKeyboardAttached exists, once LoadGraphicsServices has run.
func HasGSEventSetHardwareKeyboardAttached() bool { return symGSEventSetHardwareKeyboardAttached != 0 }

// GSEventSetHardwareKeyboardAttached calls the function of that name, which only some systems have, as it is private: ask HasGSEventSetHardwareKeyboardAttached first.
func GSEventSetHardwareKeyboardAttached(attached bool, layout uint32) {
	need(symGSEventSetHardwareKeyboardAttached, "GSEventSetHardwareKeyboardAttached")
	optGSEventSetHardwareKeyboardAttached(attached, layout)
}

var (
	symGSEventSetHardwareKeyboardAttached uintptr
)

func init() {
	graphicsServicesLib.bind(&symGSEventSetHardwareKeyboardAttached, "GSEventSetHardwareKeyboardAttached")
}
