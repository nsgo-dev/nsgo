//go:build windows

package android

import (
	"errors"
	"os"
	"syscall"
	"unsafe"
)

var (
	kernel32Lock   = syscall.NewLazyDLL("kernel32.dll")
	procLockFileEx = kernel32Lock.NewProc("LockFileEx")
)

const (
	lockfileFailImmediately = 0x00000001
	lockfileExclusiveLock   = 0x00000002
	errLockViolation        = syscall.Errno(33)
)

func lockFileExclusive(f *os.File) error {
	var ov syscall.Overlapped
	r1, _, err := procLockFileEx.Call(
		f.Fd(),
		uintptr(lockfileExclusiveLock|lockfileFailImmediately),
		0,
		1,
		0,
		uintptr(unsafe.Pointer(&ov)),
	)
	if r1 == 0 {
		return err
	}
	return nil
}

func isLockContended(err error) bool {
	return errors.Is(err, errLockViolation)
}
