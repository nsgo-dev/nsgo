//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of d3d11.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type d3d11Calls interface {
	//c0:fn procCreateDirect3D11DeviceFromDXGIDevice.Addr()
	CreateDirect3D11DeviceFromDXGIDevice(dxgi uintptr, winrt unsafe.Pointer) uintptr
	//c0:fn procD3D11CreateDevice.Addr()
	D3D11CreateDevice(a0 uintptr, driver uintptr, a2 uintptr, flags uintptr, a4 uintptr, a5 uintptr, d3dSDKVersion uintptr, device unsafe.Pointer, a8 uintptr, a9 uintptr) uintptr
}
