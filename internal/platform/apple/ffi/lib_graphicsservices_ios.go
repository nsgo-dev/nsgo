//go:build ios

package ffi

// GraphicsServices' functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type graphicsServicesCallsIos interface {
	//c0:fn symGSEventSetHardwareKeyboardAttached
	GSEventSetHardwareKeyboardAttached(attached bool, layout uint32)
}

// HasGSEventSetHardwareKeyboardAttached reports whether GSEventSetHardwareKeyboardAttached exists, once LoadGraphicsServices has run.
func HasGSEventSetHardwareKeyboardAttached() bool { return symGSEventSetHardwareKeyboardAttached != 0 }

var (
	symGSEventSetHardwareKeyboardAttached uintptr
)

func init() {
	graphicsServicesLib.bind(&symGSEventSetHardwareKeyboardAttached, "GSEventSetHardwareKeyboardAttached")
}
