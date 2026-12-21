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
	DW3CreateFontCollectionFromSet(self uintptr, set uintptr, c unsafe.Pointer) uintptr
	//c0:slot 35
	DW3GetSystemFontSet(self uintptr, system unsafe.Pointer) uintptr
	//c0:slot 43
	DW5CreateFontSetBuilder(self uintptr, builder unsafe.Pointer) uintptr
	//c0:slot 44
	DW5CreateInMemoryFontFileLoader(self uintptr, loader unsafe.Pointer) uintptr
	//c0:slot 13
	DWRegisterFontFileLoader(self uintptr, loader uintptr)
	//c0:slot 7
	FontSetBuilder1AddFontFile(self uintptr, file uintptr) uintptr
	//c0:slot 5
	FontSetBuilderAddFontSet(self uintptr, system uintptr)
	//c0:slot 6
	FontSetBuilderCreateFontSet(self uintptr, set unsafe.Pointer) uintptr
	//c0:slot 4
	MemoryLoaderCreateReference(self uintptr, f5 uintptr, d *byte, a2 uintptr, a3 uintptr, file unsafe.Pointer) uintptr
}
