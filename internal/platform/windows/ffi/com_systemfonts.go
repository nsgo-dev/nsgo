//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// Leaves: DirectWrite's factories, formats, typographies, fonts, families, collections and fallbacks involve no NSGo object; NSGo's are only a layout's inline objects and drawing effects.
//
//c0:com noreenter
type systemfontsFonts interface {
	//c0:slot 3
	CollectionGetFontFamilyCount(self uintptr) uintptr
	//c0:slot 6
	FamilyGetFamilyNames(self uintptr, names unsafe.Pointer) uintptr
	//c0:slot 17
	Font1IsMonospacedFont(self uintptr) uintptr
	//c0:slot 4
	LocalizedStringsFindLocaleName(self uintptr, enUS *uint16, idx *uint32, exists *int32) uintptr
	//c0:slot 3
	LocalizedStringsGetCount(self uintptr) uintptr
	//c0:slot 8
	LocalizedStringsGetString(self uintptr, idx uintptr, buf *uint16, a2 uintptr) uintptr
	//c0:slot 7
	LocalizedStringsGetStringLength(self uintptr, idx uintptr, length *uint32) uintptr
}
