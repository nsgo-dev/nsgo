//go:build windows

package ffi

import (
	"unsafe"
)

func DW3CreateFontCollectionFromSet(self uintptr, set uintptr, c unsafe.Pointer) uintptr {
	return comCall(self, 37, set, uintptr(c))
}

func DW3GetSystemFontSet(self uintptr, system unsafe.Pointer) uintptr {
	return comCall(self, 35, uintptr(system))
}

func DW5CreateFontSetBuilder(self uintptr, builder unsafe.Pointer) uintptr {
	return comCall(self, 43, uintptr(builder))
}

func DW5CreateInMemoryFontFileLoader(self uintptr, loader unsafe.Pointer) uintptr {
	return comCall(self, 44, uintptr(loader))
}

func DWRegisterFontFileLoader(self uintptr, loader uintptr) {
	comCall(self, 13, loader)
}

func FontSetBuilder1AddFontFile(self uintptr, file uintptr) uintptr {
	return comCall(self, 7, file)
}

func FontSetBuilderAddFontSet(self uintptr, system uintptr) {
	comCall(self, 5, system)
}

func FontSetBuilderCreateFontSet(self uintptr, set unsafe.Pointer) uintptr {
	return comCall(self, 6, uintptr(set))
}

func MemoryLoaderCreateReference(self uintptr, f5 uintptr, d *byte, a2 uintptr, a3 uintptr, file unsafe.Pointer) uintptr {
	return comCall(self, 4, f5, uintptr(unsafe.Pointer(d)), a2, a3, uintptr(file))
}
