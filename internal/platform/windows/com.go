//go:build windows

package windows

// COM: an interface pointer points to its vtable, and a method is the
// vtable's entry called with the pointer first. The backend calls methods
// through the bindings of package ffi.

import (
	"strconv"
	"strings"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

// guid is a COM interface or class ID.
type guid struct {
	a    uint32
	b, c uint16
	d    [8]byte
}

// parseGUID parses "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"; it is only
// given constants.
func parseGUID(s string) guid {
	hex := strings.ReplaceAll(s, "-", "")
	word := func(from, to int) uint64 {
		n, err := strconv.ParseUint(hex[from:to], 16, 64)
		if err != nil {
			panic("bad GUID " + s)
		}
		return n
	}
	g := guid{a: uint32(word(0, 8)), b: uint16(word(8, 12)), c: uint16(word(12, 16))}
	for i := range g.d {
		g.d[i] = byte(word(16+2*i, 18+2*i))
	}
	return g
}

func failed(hr uintptr) bool { return int32(hr) < 0 }

func hresultError(what string, hr uintptr) error {
	return hrError{what: what, hr: uint32(hr)}
}

// comObject is what a COM interface pointer points to: its vtable first.
// The array's length only bounds the indexes; Direct2D's device context
// has the longest vtable used here.
type comObject struct{ vtbl *[128]uintptr }

func (o *comObject) release() {
	if o != nil {
		ffi.ComRelease(o.ptr())
	}
}

func (o *comObject) addRef() {
	if o != nil {
		ffi.ComAddRef(o.ptr())
	}
}

// query returns o's interface iid, nil if it has none.
func (o *comObject) query(iid *guid) *comObject {
	var out *comObject
	if failed(ffi.ComQueryInterface(o.ptr(), unsafe.Pointer(iid), unsafe.Pointer(&out))) {
		return nil
	}
	return out
}

// method returns the address of o's method in slot, for the ffi.Slot
// declarations.
func (o *comObject) method(slot int) uintptr { return o.vtbl[slot] }

// ptr returns o as an argument.
func (o *comObject) ptr() uintptr { return uintptr(unsafe.Pointer(o)) }

// releaseAll releases each object and sets it to nil.
func releaseAll(objects ...**comObject) {
	for _, o := range objects {
		(*o).release()
		*o = nil
	}
}
