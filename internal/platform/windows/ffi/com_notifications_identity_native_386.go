//go:build windows

package ffi

import (
	"unsafe"
)

func Toast2GetGroup(self uintptr, group *uintptr) uintptr {
	return comCall(self, 9, uintptr(unsafe.Pointer(group)))
}

func Toast2GetTag(self uintptr, tag *uintptr) uintptr {
	return comCall(self, 7, uintptr(unsafe.Pointer(tag)))
}

func ToastGetContent(self uintptr, doc unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(doc))
}

func ToastHistory2GetHistoryID(self uintptr, aumid uintptr, list unsafe.Pointer) uintptr {
	return comCall(self, 7, aumid, uintptr(list))
}

func ToastHistoryClearID(self uintptr, aumid uintptr) {
	comCall(self, 12, aumid)
}

func XmlSerializerGetXml(self uintptr, raw *uintptr) uintptr {
	return comCall(self, 6, uintptr(unsafe.Pointer(raw)))
}
