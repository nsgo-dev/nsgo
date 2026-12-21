//go:build windows

package ffi

import (
	"syscall"
	"unsafe"
)

// The 386 fallbacks call through syscall, as c0 lacks 386
// (docs/architecture/pure-go-ffi.md, Targets c0 lacks).

// vtable returns the vtable of the COM object at self.
func vtable(self uintptr) *[1 << 10]uintptr {
	obj := *(**[1]uintptr)(unsafe.Pointer(&self))
	return *(**[1 << 10]uintptr)(unsafe.Pointer(&obj[0]))
}

// comCall calls the method in slot of the COM object at self with args,
// words that may be Go pointers converted to uintptr, which the directive
// keeps alive during the call.
//
//go:uintptrescapes
func comCall(self uintptr, slot int, args ...uintptr) uintptr {
	var buf [16]uintptr
	all := append(append(buf[:0], self), args...)
	r, _, _ := syscall.SyscallN(vtable(self)[slot], all...)
	return r
}

// doubleCallAddr is doublecall's address (call_386.s).
var doubleCallAddr uintptr

// doubleFrame is what doublecall reads and writes: the method, its
// object and the double it returned.
type doubleFrame struct {
	fn, this uintptr
	result   float64
}

// comCallDouble calls the method in slot, which takes no arguments and
// returns a double in ST(0), which SyscallN does not return: doublecall
// stores it.
func comCallDouble(self uintptr, slot int) float64 {
	f := &doubleFrame{fn: vtable(self)[slot], this: self}
	syscall.SyscallN(doubleCallAddr, uintptr(unsafe.Pointer(f)))
	return f.result
}

// Call calls fn, a function found at run time, with arguments and a result
// that are pointers or integers, through syscall.SyscallN. A Go pointer
// passed as a uintptr must be kept alive by the caller.
func Call(fn uintptr, args ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(fn, args...)
	return r
}

// CallLeaf is Call; 386 has no leaf calls.
func CallLeaf(fn uintptr, args ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(fn, args...)
	return r
}
