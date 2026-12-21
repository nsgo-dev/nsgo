//go:build darwin || (linux && !android && (amd64 || arm64)) || (windows && (amd64 || arm64))

// Package ffi holds the c0 declarations (ekesti.dev/c0) through which
// package vt calls libghostty-vt on native targets: the functions taking a
// struct or float by value, the callbacks the library calls, and Call and
// CallLeaf for the rest, whose arguments are integers or pointers. It is
// apart from the platforms' ffi packages, as base/terminal sits beside the
// backends rather than on them and the same declarations serve every
// desktop platform.
//
// The conventions every platform's ffi package follows are in
// docs/architecture/pure-go-ffi.md (c0 bindings).
package ffi

import (
	"structs"
	"unsafe"
)

// The generated files (c0_gen_*) come from the //c0: directives of this
// package's files; TestC0GeneratedFilesAreCurrent in internal/moduletest
// fails when they are stale, and rewrites them with -update.
//
//go:generate go tool c0 -targets darwin/amd64,darwin/arm64,ios/amd64,ios/arm64,linux/amd64,linux/arm64,windows/amd64,windows/arm64

// Sym holds the addresses of the functions declared here, which package vt
// finds in the library it loads before calling them.
var Sym struct {
	TerminalScrollViewport uintptr // ghostty_terminal_scroll_viewport
	TerminalGridRef        uintptr // ghostty_terminal_grid_ref
	KeyEventSetUTF8        uintptr // ghostty_key_event_set_utf8
	MouseEventSetPosition  uintptr // ghostty_mouse_event_set_position
}

// ScrollViewport is a GhosttyTerminalScrollViewport.
type ScrollViewport struct {
	_      structs.HostLayout
	Tag    int32
	_      int32
	Value0 uint64
	Value1 uint64
}

// Point is a GhosttyPoint whose value is a coordinate.
type Point struct {
	_   structs.HostLayout
	Tag int32
	_   int32
	X   uint16
	_   uint16
	Y   uint32
	_   uint64
}

// String is a GhosttyString.
type String struct {
	_   structs.HostLayout
	Ptr uintptr
	Len uintptr
}

// MousePosition is a GhosttyMousePosition.
type MousePosition struct {
	_    structs.HostLayout
	X, Y float32
}

// ghosttyLeaves set or read a value of the library's own objects and
// call nothing back: libghostty-vt calls Go only from the stream handlers
// and the PNG decoder that package vt installs, which run while it parses
// what ghostty_terminal_vt_write feeds it.
//
//c0:c noreenter
type ghosttyLeaves interface {
	//c0:fn Sym.TerminalScrollViewport
	TerminalScrollViewport(t uintptr, v ScrollViewport)
	//c0:fn Sym.TerminalGridRef
	TerminalGridRef(t uintptr, p Point, out unsafe.Pointer) int32
	//c0:fn Sym.KeyEventSetUTF8
	KeyEventSetUTF8(ev uintptr, s String) int32
	//c0:fn Sym.MouseEventSetPosition
	MouseEventSetPosition(ev uintptr, p MousePosition)
}
