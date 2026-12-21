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

func LocalizedStringsFindLocaleName(self uintptr, enUS *uint16, idx *uint32, exists *int32) uintptr {
	return comCall(self, 4, uintptr(unsafe.Pointer(enUS)), uintptr(unsafe.Pointer(idx)), uintptr(unsafe.Pointer(exists)))
}

func LocalizedStringsGetCount(self uintptr) uintptr {
	return comCall(self, 3)
}

func LocalizedStringsGetString(self uintptr, idx uintptr, buf *uint16, a2 uintptr) uintptr {
	return comCall(self, 8, idx, uintptr(unsafe.Pointer(buf)), a2)
}

func LocalizedStringsGetStringLength(self uintptr, idx uintptr, length *uint32) uintptr {
	return comCall(self, 7, idx, uintptr(unsafe.Pointer(length)))
}
