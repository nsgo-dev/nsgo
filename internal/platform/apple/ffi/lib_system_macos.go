//go:build darwin && !ios

package ffi

// System's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type systemCallsMacos interface {
	//c0:fn symProcPidpath
	ProcPidpath(pid int32, buf *byte, size uint32) int32
	//c0:fn symResponsibilityGetPidResponsibleForPid
	ResponsibilityGetPidResponsibleForPid(pid int32) int32
}

// HasProcPidpath reports whether proc_pidpath exists, once LoadSystem has run.
func HasProcPidpath() bool { return symProcPidpath != 0 }

// HasResponsibilityGetPidResponsibleForPid reports whether responsibility_get_pid_responsible_for_pid exists, once LoadSystem has run.
func HasResponsibilityGetPidResponsibleForPid() bool {
	return symResponsibilityGetPidResponsibleForPid != 0
}

var (
	symProcPidpath                           uintptr
	symResponsibilityGetPidResponsibleForPid uintptr
)

func init() {
	systemLib.bind(&symProcPidpath, "proc_pidpath")
	systemLib.bind(&symResponsibilityGetPidResponsibleForPid, "responsibility_get_pid_responsible_for_pid")
}
