//go:build windows

package ffi

func MeSetByteStream(self uintptr, stream uintptr, name uintptr) uintptr {
	return comCall(self, 45, stream, name)
}
