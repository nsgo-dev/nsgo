//go:build darwin || (linux && !android && (amd64 || arm64)) || (windows && (amd64 || arm64))

package vt

import (
	"fmt"
	"unsafe"

	"github.com/nsgo-dev/nsgo/base/terminal/internal/vt/ffi"
)

// Supported reports whether the platform can load the library.
const Supported = true

// call calls a C function whose arguments are integers or pointers. Go
// pointers converted in the call, as in uintptr(unsafe.Pointer(&x)), are
// moved to the heap and kept alive until it returns (go:uintptrescapes):
// otherwise stack growth could move x while the library uses it.
//
//go:uintptrescapes
func call(fn uintptr, args ...uintptr) uintptr { return ffi.Call(fn, args...) }

// callLeaf is call for the render state's functions, which call nothing
// back (ffi.CallLeaf).
//
//go:uintptrescapes
func callLeaf(fn uintptr, args ...uintptr) uintptr { return ffi.CallLeaf(fn, args...) }

// registerFunc binds one of the functions taking a struct or float by
// value to its declaration in package ffi.
func registerFunc(pointer any, fn uintptr) {
	switch f := pointer.(type) {
	case *func(uintptr, scrollViewport):
		ffi.Sym.TerminalScrollViewport = fn
		*f = func(t uintptr, v scrollViewport) {
			ffi.TerminalScrollViewport(t, ffi.ScrollViewport{Tag: v.tag, Value0: v.value[0], Value1: v.value[1]})
		}
	case *func(uintptr, point, *GridRef) int32:
		ffi.Sym.TerminalGridRef = fn
		*f = func(t uintptr, p point, out *GridRef) int32 {
			return ffi.TerminalGridRef(t, ffi.Point{Tag: p.tag, X: p.x, Y: p.y}, unsafe.Pointer(out))
		}
	case *func(uintptr, cString) int32:
		ffi.Sym.KeyEventSetUTF8 = fn
		*f = func(ev uintptr, s cString) int32 {
			return ffi.KeyEventSetUTF8(ev, ffi.String{Ptr: s.ptr, Len: s.len})
		}
	case *func(uintptr, mousePosition):
		ffi.Sym.MouseEventSetPosition = fn
		*f = func(ev uintptr, p mousePosition) {
			ffi.MouseEventSetPosition(ev, ffi.MousePosition{X: p.x, Y: p.y})
		}
	default:
		panic(fmt.Sprintf("vt: no declaration for %T", pointer))
	}
}

type (
	callback2 = func(uintptr, uintptr) uintptr
	callback3 = func(uintptr, uintptr, uintptr) uintptr
	callback4 = func(uintptr, uintptr, uintptr, uintptr) uintptr
	callback5 = func(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr
)

// newCallback returns the address of the callback of package ffi named
// name, which calls fn.
func newCallback(name, _ string, fn any) uintptr {
	switch name {
	case "write-pty":
		return ffi.WritePTY(fn.(callback4))
	case "bell":
		return ffi.Bell(fn.(callback2))
	case "title-changed":
		return ffi.TitleChanged(fn.(callback2))
	case "pwd-changed":
		return ffi.PwdChanged(fn.(callback2))
	case "render-hold":
		return ffi.RenderHold(fn.(callback3))
	case "clipboard-write":
		return ffi.ClipboardWrite(fn.(callback3))
	case "clipboard-read":
		return ffi.ClipboardRead(fn.(callback3))
	case "size":
		return ffi.Size(fn.(callback3))
	case "color-scheme":
		return ffi.ColorScheme(fn.(callback3))
	case "device-attributes":
		return ffi.DeviceAttributes(fn.(callback3))
	case "desktop-notification":
		return ffi.DesktopNotification(fn.(callback3))
	case "progress-report":
		return ffi.ProgressReport(fn.(callback3))
	case "semantic-prompt":
		return ffi.SemanticPrompt(fn.(callback3))
	case "no-read":
		return ffi.NoRead(fn.(callback5))
	case "decode-png":
		return ffi.DecodePNG(fn.(callback5))
	}
	panic("vt: no callback " + name)
}

func setupPlatform() {}
