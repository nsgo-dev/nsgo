package windowsinstaller

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"time"
)

// busyTimeout is how long an operation waits, its files together, for other programs to let go of them.
const busyTimeout = 10 * time.Second

// waitWhileBusy runs operation again until deadline while another program holds its file. Explorer reading a new shortcut and its icon, a virus scanner and the search indexer each open a file for a moment on their own schedule, and an app that just exited can keep its image locked as briefly, so the first refusal does not mean the file is in use to stay.
func waitWhileBusy(deadline time.Time, operation func() error) error {
	for {
		err := operation()
		if err == nil || !isBusy(err) || !time.Now().Before(deadline) {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// hresultError is a failed HRESULT.
type hresultError uint32

func (e hresultError) Error() string { return fmt.Sprintf("Windows returned HRESULT %#x", uint32(e)) }

// isBusy reports whether err is one Windows gives for a file another program holds. A mapped image gives the same access denied as missing permissions.
func isBusy(err error) bool {
	if runtime.GOOS != "windows" {
		return false
	}
	code, ok := errors.AsType[syscall.Errno](err)
	if !ok {
		status, ok := errors.AsType[hresultError](err)
		if !ok {
			return false
		}
		// Win32 errors and structured storage's, which a shortcut file gives, hold the same codes for these.
		if facility := status >> 16 & 0x1fff; facility != 7 && facility != 3 {
			return false
		}
		code = syscall.Errno(status & 0xffff)
	}
	switch code {
	case 5, 32, 33, 1224: // ERROR_ACCESS_DENIED, ERROR_SHARING_VIOLATION, ERROR_LOCK_VIOLATION, ERROR_USER_MAPPED_FILE
		return true
	}
	return false
}
