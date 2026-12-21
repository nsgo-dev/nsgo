//go:build darwin && !ios

package ffi

import "unsafe"

// System's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type systemCallsMacos interface {
	//c0:fn symProcPidpath
	ProcPidpath(pid int32, buffer *byte, buffersize uint32) int32
	//c0:fn symResponsibilityGetPidResponsibleForPid
	optResponsibilityGetPidResponsibleForPid(pid int32) int32
	//c0:fn symProcListallpids
	ProcListallpids(buffer unsafe.Pointer, buffersize int32) int32
}

// HasResponsibilityGetPidResponsibleForPid reports whether responsibility_get_pid_responsible_for_pid exists, once LoadSystem has run.
func HasResponsibilityGetPidResponsibleForPid() bool {
	return symResponsibilityGetPidResponsibleForPid != 0
}

// ResponsibilityGetPidResponsibleForPid calls the function of that name, which only some systems have, as it is private: ask HasResponsibilityGetPidResponsibleForPid first.
func ResponsibilityGetPidResponsibleForPid(pid int32) int32 {
	need(symResponsibilityGetPidResponsibleForPid, "ResponsibilityGetPidResponsibleForPid")
	return optResponsibilityGetPidResponsibleForPid(pid)
}

var (
	symProcPidpath                           uintptr
	symResponsibilityGetPidResponsibleForPid uintptr
	symProcListallpids                       uintptr
)

func init() {
	systemLib.bind(&symProcPidpath, "proc_pidpath")
	systemLib.bind(&symResponsibilityGetPidResponsibleForPid, "responsibility_get_pid_responsible_for_pid")
	systemLib.bind(&symProcListallpids, "proc_listallpids")
}
