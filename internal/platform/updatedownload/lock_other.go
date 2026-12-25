//go:build !unix

package updatedownload

import (
	"errors"
	"os"

	"github.com/nsgo-dev/nsgo/internal/filelock"
)

func openPartLock(lockPath string) (*os.File, error) {
	if info, err := os.Lstat(lockPath); err == nil && (info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular()) {
		return nil, errors.New("partial download lock is not a regular file")
	}
	return os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
}

func releasePartLock(f *os.File, lockPath string) {
	_ = filelock.Unlock(f)
	_ = f.Close()
	_ = os.Remove(lockPath)
}
