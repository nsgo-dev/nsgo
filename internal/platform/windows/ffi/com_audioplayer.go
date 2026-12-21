//go:build windows && (amd64 || arm64)

package ffi

// The COM methods of audioplayer.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type audioplayerMethods interface {
	//c0:slot 45
	MeSetByteStream(self uintptr, pByteStream uintptr, pURL uintptr) uintptr
}
