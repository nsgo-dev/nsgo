package crashreport

import (
	"os"
	"structs"
	"syscall"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/filelock/ffi"
)

const (
	lockfileFailImmediately = 0x1
	lockfileExclusiveLock   = 0x2
	errorLockViolation      = syscall.Errno(33)
)

// overlapped is Win32's OVERLAPPED.
type overlapped struct {
	_            structs.HostLayout
	internal     uintptr
	internalHigh uintptr
	offset       uint32
	offsetHigh   uint32
	event        syscall.Handle
}

func lock(file *os.File) (bool, error) {
	// Lock a byte beyond the trace, leaving writes through the runtime's duplicated handle and app reads of the diagnostic text alone.
	position := overlapped{offsetHigh: 1 << 30}
	r, errno := ffi.LockFileEx(file.Fd(), lockfileExclusiveLock|lockfileFailImmediately, 0, 1, 0, unsafe.Pointer(&position))
	if r != 0 {
		return true, nil
	}
	switch syscall.Errno(errno) {
	case errorLockViolation:
		return false, nil
	case 0:
		return false, syscall.EINVAL
	}
	return false, syscall.Errno(errno)
}
