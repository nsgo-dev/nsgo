//go:build windows

package ffi

import (
	"unsafe"
)

func DW3CreateFontCollectionFromSet(self uintptr, fontSet uintptr, fontCollection unsafe.Pointer) uintptr {
	return comCall(self, 37, fontSet, uintptr(fontCollection))
}

func DW3GetSystemFontSet(self uintptr, fontSet unsafe.Pointer) uintptr {
	return comCall(self, 35, uintptr(fontSet))
}

func DW5CreateFontSetBuilder(self uintptr, fontSetBuilder unsafe.Pointer) uintptr {
	return comCall(self, 43, uintptr(fontSetBuilder))
}

func DW5CreateInMemoryFontFileLoader(self uintptr, newLoader unsafe.Pointer) uintptr {
	return comCall(self, 44, uintptr(newLoader))
}

func DWRegisterFontFileLoader(self uintptr, fontFileLoader uintptr) {
	comCall(self, 13, fontFileLoader)
}

func FontSetBuilder1AddFontFile(self uintptr, fontFile uintptr) uintptr {
	return comCall(self, 7, fontFile)
}

func FontSetBuilderAddFontSet(self uintptr, fontSet uintptr) {
	comCall(self, 5, fontSet)
}

func FontSetBuilderCreateFontSet(self uintptr, fontSet unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(fontSet))
}

func MemoryLoaderCreateReference(self uintptr, factory uintptr, fontData *byte, fontDataSize uintptr, ownerObject uintptr, fontFile unsafe.Pointer) uintptr {
	return comCall(self, 4, factory, uintptr(unsafe.Pointer(fontData)), fontDataSize, ownerObject, uintptr(fontFile))
}
