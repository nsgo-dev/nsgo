//go:build windows && (amd64 || arm64)

package ffi

// The COM methods of audio_native.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type audioNativeMethods interface {
	//c0:slot 27
	GetRate(self uintptr, pRatio *float32)
	//c0:slot 13
	GetVolume(self uintptr, pVolume *float32)
}
