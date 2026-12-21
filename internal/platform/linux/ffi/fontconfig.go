//go:build linux && !android

package ffi

import "unsafe"

// fontconfigSymbols holds the addresses of Fontconfig's functions.
type fontconfigSymbols struct {
	FcConfigAppFontAddFile uintptr // FcConfigAppFontAddFile
	FcConfigSubstitute     uintptr // FcConfigSubstitute
	FcDefaultSubstitute    uintptr // FcDefaultSubstitute
	FcFontList             uintptr // FcFontList
	FcFontMatch            uintptr // FcFontMatch
	FcFontSetDestroy       uintptr // FcFontSetDestroy
	FcGetVersion           uintptr // FcGetVersion
	FcNameParse            uintptr // FcNameParse
	FcObjectSetAdd         uintptr // FcObjectSetAdd
	FcObjectSetCreate      uintptr // FcObjectSetCreate
	FcObjectSetDestroy     uintptr // FcObjectSetDestroy
	FcPatternCreate        uintptr // FcPatternCreate
	FcPatternDestroy       uintptr // FcPatternDestroy
	FcPatternGetInteger    uintptr // FcPatternGetInteger
	FcPatternGetString     uintptr // FcPatternGetString
}

// fontconfigLeaves are leaves: Fontconfig reads and matches fonts.
//
//c0:c noreenter
type fontconfigLeaves interface {
	//c0:fn Sym.FcConfigAppFontAddFile
	FcConfigAppFontAddFile(config uintptr, file *byte) int32
	//c0:fn Sym.FcConfigSubstitute
	FcConfigSubstitute(config uintptr, pattern uintptr, kind int32) int32
	//c0:fn Sym.FcDefaultSubstitute
	FcDefaultSubstitute(pattern uintptr)
	//c0:fn Sym.FcFontList
	FcFontList(config uintptr, pattern uintptr, os uintptr) unsafe.Pointer
	//c0:fn Sym.FcFontMatch
	FcFontMatch(config uintptr, pattern uintptr, result *int32) uintptr
	//c0:fn Sym.FcFontSetDestroy
	FcFontSetDestroy(fs unsafe.Pointer)
	//c0:fn Sym.FcGetVersion
	FcGetVersion() int32
	//c0:fn Sym.FcNameParse
	FcNameParse(name *byte) uintptr
	//c0:fn Sym.FcObjectSetAdd
	FcObjectSetAdd(os uintptr, object *byte) int32
	//c0:fn Sym.FcObjectSetCreate
	FcObjectSetCreate() uintptr
	//c0:fn Sym.FcObjectSetDestroy
	FcObjectSetDestroy(os uintptr)
	//c0:fn Sym.FcPatternCreate
	FcPatternCreate() uintptr
	//c0:fn Sym.FcPatternDestroy
	FcPatternDestroy(pattern uintptr)
	//c0:fn Sym.FcPatternGetInteger
	FcPatternGetInteger(pattern uintptr, object *byte, n int32, i *int32) int32
	//c0:fn Sym.FcPatternGetString
	FcPatternGetString(pattern uintptr, object *byte, n int32, s *uintptr) int32
}
