//go:build windows

package ffi

import (
	"unsafe"
)

func CreateDirect3D11DeviceFromDXGIDevice(dxgi uintptr, winrt unsafe.Pointer) uintptr {
	r, _, _ := ProcCreateDirect3D11DeviceFromDXGIDevice.Call(dxgi, uintptr(winrt))
	return r
}

func D3D11CreateDevice(a0 uintptr, driver uintptr, a2 uintptr, flags uintptr, a4 uintptr, a5 uintptr, d3dSDKVersion uintptr, device unsafe.Pointer, a8 uintptr, a9 uintptr) uintptr {
	r, _, _ := procD3D11CreateDevice.Call(a0, driver, a2, flags, a4, a5, d3dSDKVersion, uintptr(device), a8, a9)
	return r
}
