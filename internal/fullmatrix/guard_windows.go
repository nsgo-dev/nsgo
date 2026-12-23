package fullmatrix

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

const exeSuffix = ".exe"

// runGo runs the real go in a job that closes with the guard, so killing the guard, as a test's context does, ends that go and what it started.
func runGo(real string, args []string) int {
	if job, err := windows.CreateJobObject(nil, nil); err == nil {
		var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
		limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
		if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
			uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err == nil {
			windows.AssignProcessToJobObject(job, windows.CurrentProcess())
		}
	}
	return runChild(real, args)
}
