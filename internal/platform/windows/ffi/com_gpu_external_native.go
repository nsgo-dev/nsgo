//go:build windows && (amd64 || arm64)

package ffi

// The COM methods of gpu_external_native.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type gpuExternalNativeMethods interface {
	//c0:slot 13
	DXGIResource1CreateSharedHandle(self uintptr, pAttributes uintptr, dwAccess uintptr, lpName uintptr, pHandle *uintptr) uintptr
}
