//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of ole32.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type ole32Calls interface {
	//c0:fn procCoCreateInstance.Addr()
	CoCreateInstance(clsidMMDeviceEnumerator unsafe.Pointer, a1 uintptr, clsctxInprocServer uintptr, iidMMDeviceEnumerator unsafe.Pointer, automation unsafe.Pointer) uintptr
	//c0:fn procCoGetApartmentType.Addr()
	CoGetApartmentType(apartment *uint32, qualifier *uint32) uintptr
	//c0:fn procCoInitializeEx.Addr()
	CoInitializeEx(a0 uintptr, coinitMultithreaded uintptr) uintptr
	//c0:fn procCoRegisterClassObject.Addr()
	CoRegisterClassObject(clsid unsafe.Pointer, factory uintptr, clsctxLocalServer uintptr, regclsMultipleUse uintptr, cookie *uint32) uintptr
	//c0:fn procCoRevokeClassObject.Addr()
	CoRevokeClassObject(cookie uintptr)
	//c0:fn procCoUninitialize.Addr()
	CoUninitialize()
	//c0:fn procDoDragDrop.Addr()
	DoDragDrop(dataObj unsafe.Pointer, dropSrc unsafe.Pointer, allowed uintptr, effect *uint32) uintptr
	//c0:fn procOleDuplicateData.Addr()
	OleDuplicateData(handle uintptr, format uintptr, a2 uintptr) uintptr
	//c0:fn procOleInitialize.Addr()
	OleInitialize(a0 uintptr) uintptr
	//c0:fn procOleUninitialize.Addr()
	OleUninitialize()
	//c0:fn procPropVariantClear.Addr()
	PropVariantClear(value unsafe.Pointer)
	//c0:fn procRegisterDragDrop.Addr()
	RegisterDragDrop(hwnd uintptr, target uintptr) uintptr
	//c0:fn procReleaseStgMedium.Addr()
	ReleaseStgMedium(m unsafe.Pointer)
	//c0:fn procRevokeDragDrop.Addr()
	RevokeDragDrop(hwnd uintptr) uintptr
	//c0:fn ProcCoIncrementMTAUsage.Addr()
	CoIncrementMTAUsage(cookie *uintptr) uintptr
}

// Leaves: allocating and freeing memory and strings releases no object.
//
//c0:c noreenter
type ole32Strings interface {
	//c0:fn procCLSIDFromString.Addr()
	CLSIDFromString(class *uint16, want unsafe.Pointer) uintptr
	//c0:fn procCoTaskMemAlloc.Addr()
	CoTaskMemAlloc(n uintptr) uintptr
	//c0:fn procCoTaskMemFree.Addr()
	CoTaskMemFree(idPtr unsafe.Pointer)
}
