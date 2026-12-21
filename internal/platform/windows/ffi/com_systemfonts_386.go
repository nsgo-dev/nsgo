//go:build windows

package ffi

import (
	"unsafe"
)

func CollectionGetFontFamilyCount(self uintptr) uintptr {
	return comCall(self, 3)
}

func FamilyGetFamilyNames(self uintptr, names unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(names))
}

func Font1IsMonospacedFont(self uintptr) uintptr {
	return comCall(self, 17)
}

func LocalizedStringsFindLocaleName(self uintptr, localeName *uint16, index *uint32, exists *int32) uintptr {
	return comCall(self, 4, uintptr(unsafe.Pointer(localeName)), uintptr(unsafe.Pointer(index)), uintptr(unsafe.Pointer(exists)))
}

func LocalizedStringsGetCount(self uintptr) uintptr {
	return comCall(self, 3)
}

func LocalizedStringsGetString(self uintptr, index uintptr, stringBuffer *uint16, size uintptr) uintptr {
	return comCall(self, 8, index, uintptr(unsafe.Pointer(stringBuffer)), size)
}

func LocalizedStringsGetStringLength(self uintptr, index uintptr, length *uint32) uintptr {
	return comCall(self, 7, index, uintptr(unsafe.Pointer(length)))
}
