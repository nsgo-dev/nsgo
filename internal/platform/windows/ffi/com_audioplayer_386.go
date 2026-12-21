//go:build windows

package ffi

func MeSetByteStream(self uintptr, pByteStream uintptr, pURL uintptr) uintptr {
	return comCall(self, 45, pByteStream, pURL)
}
