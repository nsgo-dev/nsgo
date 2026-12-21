//go:build windows

package ffi

import (
	"unsafe"
)

func CLSIDFromString(lpsz *uint16, pclsid unsafe.Pointer) uintptr {
	r, _, _ := procCLSIDFromString.Call(uintptr(unsafe.Pointer(lpsz)), uintptr(pclsid))
	return r
}

func CoCreateInstance(rclsid unsafe.Pointer, pUnkOuter uintptr, dwClsContext uintptr, riid unsafe.Pointer, ppv unsafe.Pointer) uintptr {
	r, _, _ := procCoCreateInstance.Call(uintptr(rclsid), pUnkOuter, dwClsContext, uintptr(riid), uintptr(ppv))
	return r
}

func CoGetApartmentType(pAptType *uint32, pAptQualifier *uint32) uintptr {
	r, _, _ := procCoGetApartmentType.Call(uintptr(unsafe.Pointer(pAptType)), uintptr(unsafe.Pointer(pAptQualifier)))
	return r
}

func CoInitializeEx(pvReserved uintptr, dwCoInit uintptr) uintptr {
	r, _, _ := procCoInitializeEx.Call(pvReserved, dwCoInit)
	return r
}

func CoRegisterClassObject(rclsid unsafe.Pointer, pUnk uintptr, dwClsContext uintptr, flags uintptr, lpdwRegister *uint32) uintptr {
	r, _, _ := procCoRegisterClassObject.Call(uintptr(rclsid), pUnk, dwClsContext, flags, uintptr(unsafe.Pointer(lpdwRegister)))
	return r
}

func CoRevokeClassObject(dwRegister uintptr) {
	procCoRevokeClassObject.Call(dwRegister)
}

func CoTaskMemAlloc(cb uintptr) uintptr {
	r, _, _ := procCoTaskMemAlloc.Call(cb)
	return r
}

func CoTaskMemFree(pv unsafe.Pointer) {
	procCoTaskMemFree.Call(uintptr(pv))
}

func CoUninitialize() {
	procCoUninitialize.Call()
}

func DoDragDrop(pDataObj unsafe.Pointer, pDropSource unsafe.Pointer, dwOKEffects uintptr, pdwEffect *uint32) uintptr {
	r, _, _ := procDoDragDrop.Call(uintptr(pDataObj), uintptr(pDropSource), dwOKEffects, uintptr(unsafe.Pointer(pdwEffect)))
	return r
}

func OleDuplicateData(hSrc uintptr, cfFormat uintptr, uiFlags uintptr) uintptr {
	r, _, _ := procOleDuplicateData.Call(hSrc, cfFormat, uiFlags)
	return r
}

func OleInitialize(pvReserved uintptr) uintptr {
	r, _, _ := procOleInitialize.Call(pvReserved)
	return r
}

func OleUninitialize() {
	procOleUninitialize.Call()
}

func PropVariantClear(pvar unsafe.Pointer) {
	procPropVariantClear.Call(uintptr(pvar))
}

func RegisterDragDrop(hwnd uintptr, pDropTarget uintptr) uintptr {
	r, _, _ := procRegisterDragDrop.Call(hwnd, pDropTarget)
	return r
}

func ReleaseStgMedium(pMedium unsafe.Pointer) {
	procReleaseStgMedium.Call(uintptr(pMedium))
}

func RevokeDragDrop(hwnd uintptr) uintptr {
	r, _, _ := procRevokeDragDrop.Call(hwnd)
	return r
}

func CoIncrementMTAUsage(pCookie *uintptr) uintptr {
	r, _, _ := ProcCoIncrementMTAUsage.Call(uintptr(unsafe.Pointer(pCookie)))
	return r
}
