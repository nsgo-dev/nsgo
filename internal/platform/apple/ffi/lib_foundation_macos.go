//go:build darwin && !ios

package ffi

import (
	"unsafe"
)

// Foundation's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type foundationCallsMacos interface {
	//c0:fn symNSExtensionMain
	NSExtensionMain(argc int, argv unsafe.Pointer) int
}

var (
	symNSExtensionMain uintptr
)

func init() {
	foundationLib.bind(&symNSExtensionMain, "NSExtensionMain")
}
