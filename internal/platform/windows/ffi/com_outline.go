//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// Leaves: DirectWrite's factories, formats, typographies, fonts, families, collections and fallbacks involve no NSGo object; NSGo's are only a layout's inline objects and drawing effects.
//
//c0:com noreenter
type outlineFonts interface {
	//c0:slot 8
	FontFaceGetMetrics(self uintptr, fontFaceMetrics unsafe.Pointer)
}
