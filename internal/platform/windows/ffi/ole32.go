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
	CoCreateInstance(rclsid unsafe.Pointer, pUnkOuter uintptr, dwClsContext uintptr, riid unsafe.Pointer, ppv unsafe.Pointer) uintptr
	//c0:fn procCoGetApartmentType.Addr()
	CoGetApartmentType(pAptType *uint32, pAptQualifier *uint32) uintptr
	//c0:fn procCoInitializeEx.Addr()
	CoInitializeEx(pvReserved uintptr, dwCoInit uintptr) uintptr
	//c0:fn procCoRegisterClassObject.Addr()
	CoRegisterClassObject(rclsid unsafe.Pointer, pUnk uintptr, dwClsContext uintptr, flags uintptr, lpdwRegister *uint32) uintptr
	//c0:fn procCoRevokeClassObject.Addr()
	CoRevokeClassObject(dwRegister uintptr)
	//c0:fn procCoUninitialize.Addr()
	CoUninitialize()
	//c0:fn procDoDragDrop.Addr()
	DoDragDrop(pDataObj unsafe.Pointer, pDropSource unsafe.Pointer, dwOKEffects uintptr, pdwEffect *uint32) uintptr
	//c0:fn procOleDuplicateData.Addr()
	OleDuplicateData(hSrc uintptr, cfFormat uintptr, uiFlags uintptr) uintptr
	//c0:fn procOleInitialize.Addr()
	OleInitialize(pvReserved uintptr) uintptr
	//c0:fn procOleUninitialize.Addr()
	OleUninitialize()
	//c0:fn procPropVariantClear.Addr()
	PropVariantClear(pvar unsafe.Pointer)
	//c0:fn procRegisterDragDrop.Addr()
	RegisterDragDrop(hwnd uintptr, pDropTarget uintptr) uintptr
	//c0:fn procReleaseStgMedium.Addr()
	ReleaseStgMedium(pMedium unsafe.Pointer)
	//c0:fn procRevokeDragDrop.Addr()
	RevokeDragDrop(hwnd uintptr) uintptr
	//c0:fn ProcCoIncrementMTAUsage.Addr()
	CoIncrementMTAUsage(pCookie *uintptr) uintptr
}

// Leaves: allocating and freeing memory and strings releases no object.
//
//c0:c noreenter
type ole32Strings interface {
	//c0:fn procCLSIDFromString.Addr()
	CLSIDFromString(lpsz *uint16, pclsid unsafe.Pointer) uintptr
	//c0:fn procCoTaskMemAlloc.Addr()
	CoTaskMemAlloc(cb uintptr) uintptr
	//c0:fn procCoTaskMemFree.Addr()
	CoTaskMemFree(pv unsafe.Pointer)
}
