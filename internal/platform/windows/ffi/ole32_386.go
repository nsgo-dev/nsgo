//go:build windows

package ffi

import (
	"unsafe"
)

func CLSIDFromString(class *uint16, want unsafe.Pointer) uintptr {
	r, _, _ := procCLSIDFromString.Call(uintptr(unsafe.Pointer(class)), uintptr(want))
	return r
}

func CoCreateInstance(clsidMMDeviceEnumerator unsafe.Pointer, a1 uintptr, clsctxInprocServer uintptr, iidMMDeviceEnumerator unsafe.Pointer, automation unsafe.Pointer) uintptr {
	r, _, _ := procCoCreateInstance.Call(uintptr(clsidMMDeviceEnumerator), a1, clsctxInprocServer, uintptr(iidMMDeviceEnumerator), uintptr(automation))
	return r
}

func CoGetApartmentType(apartment *uint32, qualifier *uint32) uintptr {
	r, _, _ := procCoGetApartmentType.Call(uintptr(unsafe.Pointer(apartment)), uintptr(unsafe.Pointer(qualifier)))
	return r
}

func CoInitializeEx(a0 uintptr, coinitMultithreaded uintptr) uintptr {
	r, _, _ := procCoInitializeEx.Call(a0, coinitMultithreaded)
	return r
}

func CoRegisterClassObject(clsid unsafe.Pointer, factory uintptr, clsctxLocalServer uintptr, regclsMultipleUse uintptr, cookie *uint32) uintptr {
	r, _, _ := procCoRegisterClassObject.Call(uintptr(clsid), factory, clsctxLocalServer, regclsMultipleUse, uintptr(unsafe.Pointer(cookie)))
	return r
}

func CoRevokeClassObject(cookie uintptr) {
	procCoRevokeClassObject.Call(cookie)
}

func CoTaskMemAlloc(n uintptr) uintptr {
	r, _, _ := procCoTaskMemAlloc.Call(n)
	return r
}

func CoTaskMemFree(idPtr unsafe.Pointer) {
	procCoTaskMemFree.Call(uintptr(idPtr))
}

func CoUninitialize() {
	procCoUninitialize.Call()
}

func DoDragDrop(dataObj unsafe.Pointer, dropSrc unsafe.Pointer, allowed uintptr, effect *uint32) uintptr {
	r, _, _ := procDoDragDrop.Call(uintptr(dataObj), uintptr(dropSrc), allowed, uintptr(unsafe.Pointer(effect)))
	return r
}

func OleDuplicateData(handle uintptr, format uintptr, a2 uintptr) uintptr {
	r, _, _ := procOleDuplicateData.Call(handle, format, a2)
	return r
}

func OleInitialize(a0 uintptr) uintptr {
	r, _, _ := procOleInitialize.Call(a0)
	return r
}

func OleUninitialize() {
	procOleUninitialize.Call()
}

func PropVariantClear(value unsafe.Pointer) {
	procPropVariantClear.Call(uintptr(value))
}

func RegisterDragDrop(hwnd uintptr, target uintptr) uintptr {
	r, _, _ := procRegisterDragDrop.Call(hwnd, target)
	return r
}

func ReleaseStgMedium(m unsafe.Pointer) {
	procReleaseStgMedium.Call(uintptr(m))
}

func RevokeDragDrop(hwnd uintptr) uintptr {
	r, _, _ := procRevokeDragDrop.Call(hwnd)
	return r
}

func CoIncrementMTAUsage(cookie *uintptr) uintptr {
	r, _, _ := ProcCoIncrementMTAUsage.Call(uintptr(unsafe.Pointer(cookie)))
	return r
}
