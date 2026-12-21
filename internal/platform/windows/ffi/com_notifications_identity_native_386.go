//go:build windows

package ffi

import (
	"unsafe"
)

func Toast2GetGroup(self uintptr, value *uintptr) uintptr {
	return comCall(self, 9, uintptr(unsafe.Pointer(value)))
}

func Toast2GetTag(self uintptr, value *uintptr) uintptr {
	return comCall(self, 7, uintptr(unsafe.Pointer(value)))
}

func ToastGetContent(self uintptr, value unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(value))
}

func ToastHistory2GetHistoryID(self uintptr, applicationId uintptr, result unsafe.Pointer) uintptr {
	return comCall(self, 7, applicationId, uintptr(result))
}

func ToastHistoryClearID(self uintptr, applicationId uintptr) {
	comCall(self, 12, applicationId)
}

func XmlSerializerGetXml(self uintptr, outerXml *uintptr) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(outerXml)))
}
