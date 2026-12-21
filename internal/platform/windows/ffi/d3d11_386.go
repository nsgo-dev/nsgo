//go:build windows

package ffi

import (
	"unsafe"
)

func CreateDirect3D11DeviceFromDXGIDevice(dxgiDevice uintptr, graphicsDevice unsafe.Pointer) uintptr {
	r, _, _ := ProcCreateDirect3D11DeviceFromDXGIDevice.Call(dxgiDevice, uintptr(graphicsDevice))
	return r
}

func D3D11CreateDevice(pAdapter uintptr, driverType uintptr, software uintptr, flags uintptr, pFeatureLevels uintptr, featureLevels uintptr, sDKVersion uintptr, ppDevice unsafe.Pointer, pFeatureLevel uintptr, ppImmediateContext uintptr) uintptr {
	r, _, _ := procD3D11CreateDevice.Call(pAdapter, driverType, software, flags, pFeatureLevels, featureLevels, sDKVersion, uintptr(ppDevice), pFeatureLevel, ppImmediateContext)
	return r
}
