//go:build windows

package ffi

import (
	"unsafe"
)

func D3D1OpenSharedResource1(self uintptr, hResource uintptr, returnedInterface unsafe.Pointer, ppResource unsafe.Pointer) uintptr {
	return comCall(self, 48, hResource, uintptr(returnedInterface), uintptr(ppResource))
}

func D3D3CreateSRV1(self uintptr, pResource uintptr, pDesc1 unsafe.Pointer, ppSRView1 unsafe.Pointer) uintptr {
	return comCall(self, 57, pResource, uintptr(pDesc1), uintptr(ppSRView1))
}

func Tex2DGetDesc(self uintptr, pDesc unsafe.Pointer) {
	comCall(self, 10, uintptr(pDesc))
}

func KeyedMutexAcquireSync(self uintptr, key uint64, dwMilliseconds uint32) uintptr {
	return comCall(self, 8, uintptr(uint32(key)), uintptr(uint64(key)>>32), uintptr(dwMilliseconds))
}

func KeyedMutexReleaseSync(self uintptr, key uint64) uintptr {
	return comCall(self, 9, uintptr(uint32(key)), uintptr(uint64(key)>>32))
}
