//go:build linux && !android

package linux

import (
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// bindSym finds name in lib and stores its address at p, a field of
// ffi.Sym through which the c0 declarations of internal/platform/linux/ffi
// call it, panicking when lib lacks it.
func bindSym(p *uintptr, lib uintptr, name string) {
	addr, err := purego.Dlsym(lib, name)
	if err != nil {
		panic(err)
	}
	*p = addr
}

// tryBindSym finds name in lib and stores its address at p, reporting
// false, and leaving p alone, if lib is unloaded or lacks name.
func tryBindSym(p *uintptr, lib uintptr, name string) bool {
	if lib == 0 {
		return false
	}
	addr, err := purego.Dlsym(lib, name)
	if err != nil {
		return false
	}
	*p = addr
	return true
}

// Static NUL-terminated C strings for hot-path GTK/GObject calls.
var (
	cstrNotifyHasFocus = cstr("notify::has-focus")
	cstrNsgoViewName   = cstr("NsgoView")
	cstrEmptyByte      byte
)

// pangoLayoutSetTextStr sets layout's text without allocating a NUL-terminated
// copy: pango_layout_set_text reads exactly len(text) bytes when length >= 0.
func pangoLayoutSetTextStr(layout uintptr, text string) {
	if len(text) == 0 {
		ffi.PangoLayoutSetText(layout, &cstrEmptyByte, 0)
		return
	}
	ffi.PangoLayoutSetText(layout, unsafe.StringData(text), int32(len(text)))
}
