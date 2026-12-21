//go:build darwin

package ffi

import (
	"structs"
	"sync"

	"github.com/ebitengine/purego"
)

// library is a system library whose functions the lib_*.go files declare,
// loaded and bound the first time its Load function runs, so an app loads
// only the frameworks it uses. Each declaration calls the symbol variable
// bind gave it, which stays 0 for a function the system lacks: the
// backend checks Has<Function> before calling one that older systems may
// not have.
type library struct {
	path     string
	once     sync.Once
	bindings []binding
	ok       bool
}

type binding struct {
	addr *uintptr
	name string
}

// bind adds a symbol for load to find. Only the lib_*.go files' init
// functions call it.
func (l *library) bind(addr *uintptr, name string) {
	l.bindings = append(l.bindings, binding{addr, name})
}

// rtldDefault is dlsym's handle searching every image the process loaded.
const rtldDefault = purego.RTLD_DEFAULT

// bindAll finds each binding's symbol in lib, a handle dlopen returned,
// returning the name of the first lib lacks, with none bound, or "".
func bindAll(lib uintptr, bindings []binding) (missing string) {
	addrs := make([]uintptr, len(bindings))
	for i, b := range bindings {
		addr, err := purego.Dlsym(lib, b.name)
		if err != nil || addr == 0 {
			return b.name
		}
		addrs[i] = addr
	}
	for i, b := range bindings {
		*b.addr = addrs[i]
	}
	return ""
}

func (l *library) load() bool {
	l.once.Do(func() {
		h, err := purego.Dlopen(l.path, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		l.ok = true
		for _, b := range l.bindings {
			if addr, err := purego.Dlsym(h, b.name); err == nil {
				*b.addr = addr
			}
		}
	})
	return l.ok
}

// CFRange is CoreFoundation's range, in UTF-16 units.
type CFRange struct {
	_                structs.HostLayout
	Location, Length int
}

// AffineTransform is CoreGraphics' CGAffineTransform.
type AffineTransform struct {
	_                structs.HostLayout
	A, B, C, D, X, Y float64
}

// CMTime is CoreMedia's CMTime.
type CMTime struct {
	_         structs.HostLayout
	Value     int64
	Timescale int32
	Flags     uint32
	Epoch     int64
}

// need panics naming function, an optional symbol (lib_*.go) the system
// lacks, rather than calling address zero.
func need(sym uintptr, function string) {
	if sym == 0 {
		panic("ffi: this system has no " + function + "; ask Has" + function + " before calling it")
	}
}
