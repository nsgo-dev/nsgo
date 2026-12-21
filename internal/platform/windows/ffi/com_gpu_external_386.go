//go:build windows

package ffi

import (
	"unsafe"
)

func D3D1OpenSharedResource1(self uintptr, handle uintptr, iidD3D11Texture2D unsafe.Pointer, tex unsafe.Pointer) uintptr {
	return comCall(self, 48, handle, uintptr(iidD3D11Texture2D), uintptr(tex))
}

func D3D3CreateSRV1(self uintptr, tex uintptr, srv1 unsafe.Pointer, srv unsafe.Pointer) uintptr {
	return comCall(self, 57, tex, uintptr(srv1), uintptr(srv))
}

func Tex2DGetDesc(self uintptr, td unsafe.Pointer) {
	comCall(self, 10, uintptr(td))
}

func KeyedMutexAcquireSync(self uintptr, key uint64, milliseconds uint32) uintptr {
	return comCall(self, 8, uintptr(uint32(key)), uintptr(uint64(key)>>32), uintptr(milliseconds))
}

func KeyedMutexReleaseSync(self uintptr, key uint64) uintptr {
	return comCall(self, 9, uintptr(uint32(key)), uintptr(uint64(key)>>32))
}
