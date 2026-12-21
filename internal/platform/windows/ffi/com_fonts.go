//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The COM methods of fonts.go reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:com
type fontsMethods interface {
	//c0:slot 37
	DW3CreateFontCollectionFromSet(self uintptr, fontSet uintptr, fontCollection unsafe.Pointer) uintptr
	//c0:slot 35
	DW3GetSystemFontSet(self uintptr, fontSet unsafe.Pointer) uintptr
	//c0:slot 43
	DW5CreateFontSetBuilder(self uintptr, fontSetBuilder unsafe.Pointer) uintptr
	//c0:slot 44
	DW5CreateInMemoryFontFileLoader(self uintptr, newLoader unsafe.Pointer) uintptr
	//c0:slot 13
	DWRegisterFontFileLoader(self uintptr, fontFileLoader uintptr)
	//c0:slot 7
	FontSetBuilder1AddFontFile(self uintptr, fontFile uintptr) uintptr
	//c0:slot 5
	FontSetBuilderAddFontSet(self uintptr, fontSet uintptr)
	//c0:slot 6
	FontSetBuilderCreateFontSet(self uintptr, fontSet unsafe.Pointer) uintptr
	//c0:slot 4
	MemoryLoaderCreateReference(self uintptr, factory uintptr, fontData *byte, fontDataSize uintptr, ownerObject uintptr, fontFile unsafe.Pointer) uintptr
}
