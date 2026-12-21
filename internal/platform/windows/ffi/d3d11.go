//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of d3d11.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type d3d11Calls interface {
	//c0:fn ProcCreateDirect3D11DeviceFromDXGIDevice.Addr()
	CreateDirect3D11DeviceFromDXGIDevice(dxgiDevice uintptr, graphicsDevice unsafe.Pointer) uintptr
	//c0:fn procD3D11CreateDevice.Addr()
	D3D11CreateDevice(pAdapter uintptr, driverType uintptr, software uintptr, flags uintptr, pFeatureLevels uintptr, featureLevels uintptr, sDKVersion uintptr, ppDevice unsafe.Pointer, pFeatureLevel uintptr, ppImmediateContext uintptr) uintptr
}
