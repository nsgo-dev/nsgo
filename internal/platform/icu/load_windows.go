//go:build windows

package icu

import (
	"runtime"
	"syscall"

	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

// load binds icu.dll, which Windows 10 1903 and later ship with unversioned
// symbols. Its functions are cdecl, which syscall's calls make only off 386.
func load() bool {
	if runtime.GOARCH == "386" || ffi.ModIcu.Load() != nil {
		return false
	}
	for _, p := range []*syscall.LazyProc{ffi.ProcUbrkOpen, ffi.ProcUbrkClose, ffi.ProcUbrkFirst, ffi.ProcUbrkNext, ffi.ProcUbrkFollowing, ffi.ProcUbrkPreceding} {
		if p.Find() != nil {
			return false
		}
	}
	ubrkOpen, ubrkClose, ubrkFirst = ffi.UbrkOpen, ffi.UbrkClose, ffi.UbrkFirst
	ubrkNext, ubrkFollowing, ubrkPreceding = ffi.UbrkNext, ffi.UbrkFollowing, ffi.UbrkPreceding
	return true
}
