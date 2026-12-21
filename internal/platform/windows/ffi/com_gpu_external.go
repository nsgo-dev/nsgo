//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// Leaves: Direct3D 11's device, immediate context and DXGI's adapters run no application code.
//
//c0:com noreenter
type gpuExternalDirect3d interface {
	//c0:slot 48
	D3D1OpenSharedResource1(self uintptr, hResource uintptr, returnedInterface unsafe.Pointer, ppResource unsafe.Pointer) uintptr
	//c0:slot 57
	D3D3CreateSRV1(self uintptr, pResource uintptr, pDesc1 unsafe.Pointer, ppSRView1 unsafe.Pointer) uintptr
	//c0:slot 10
	Tex2DGetDesc(self uintptr, pDesc unsafe.Pointer)
}

// A keyed mutex's waits reenter as a precaution: they block for another device's release, and no one has shown they run no Go.
//
//c0:com
type keyedMutexMethods interface {
	//c0:slot 8
	KeyedMutexAcquireSync(self uintptr, key uint64, dwMilliseconds uint32) uintptr
	//c0:slot 9
	KeyedMutexReleaseSync(self uintptr, key uint64) uintptr
}
