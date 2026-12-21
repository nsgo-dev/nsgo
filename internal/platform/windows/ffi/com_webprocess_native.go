//go:build windows && (amd64 || arm64)

package ffi

// The COM methods of webprocess_native.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type webprocessNativeMethods interface {
	//c0:slot 37
	WebGetBrowserProcessID(self uintptr, browser *uint32)
}
