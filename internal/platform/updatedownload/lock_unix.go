//go:build unix

package updatedownload

import (
	"errors"
	"os"
	"syscall"

	"github.com/nsgo-dev/nsgo/internal/filelock"
)

func openPartLock(lockPath string) (*os.File, error) {
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		_ = f.Close()
		if err != nil {
			return nil, err
		}
		return nil, errors.New("partial download lock is not a regular file")
	}
	return f, nil
}

func releasePartLock(f *os.File, lockPath string) {
	// Remove while holding the flock so a contending opener sees EWOULDBLOCK
	// until this download has completely finished touching the partial files.
	_ = os.Remove(lockPath)
	_ = filelock.Unlock(f)
	_ = f.Close()
}
