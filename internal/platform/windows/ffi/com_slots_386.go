//go:build windows

package ffi

import (
	"math"
	"syscall"
	"unsafe"
)

func SlotOut(fn uintptr, self uintptr, out unsafe.Pointer) uintptr {
	r, _, _ := syscall.SyscallN(fn, self, uintptr(out))
	return r
}

func SlotWord(fn uintptr, self uintptr, v uintptr) uintptr {
	r, _, _ := syscall.SyscallN(fn, self, v)
	return r
}

func SlotFloat(fn uintptr, self uintptr, v float32) uintptr {
	r, _, _ := syscall.SyscallN(fn, self, uintptr(math.Float32bits(v)))
	return r
}

func SlotPoint(fn uintptr, self uintptr, p Point) uintptr {
	r, _, _ := syscall.SyscallN(fn, self, uintptr(p.X), uintptr(p.Y))
	return r
}

func SlotUint64(fn uintptr, self uintptr, v uint64) uintptr {
	r, _, _ := syscall.SyscallN(fn, self, uintptr(uint32(v)), uintptr(uint64(v)>>32))
	return r
}

func SlotWordOut(fn uintptr, self uintptr, v uintptr, out unsafe.Pointer) uintptr {
	r, _, _ := syscall.SyscallN(fn, self, v, uintptr(out))
	return r
}
