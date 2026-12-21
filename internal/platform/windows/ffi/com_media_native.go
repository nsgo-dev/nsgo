//go:build windows && (amd64 || arm64)

package ffi

// The COM methods of media_native.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type mediaNativeMethods interface {
	//c0:slot 5
	DragLeave(self uintptr)
}
