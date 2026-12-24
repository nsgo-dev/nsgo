package updatedownload

import (
	"errors"
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/filelock"
)

// ErrDownloadInProgress reports that another download already holds the
// cross-process lock on the same partial update file.
var ErrDownloadInProgress = errors.New("updater: another download of this update is in progress")

// partLockPath is the lock file guarding a partial download at partName.
func partLockPath(partName string) string { return partName + ".lock" }

// lockPart takes a non-blocking exclusive cross-process lock on partName's
// lock file (flock on Unix, LockFileEx on Windows, unguarded where the target
// offers no OS file locks). The returned release function unlocks, closes and
// removes the lock file.
func lockPart(partName string) (func(), error) {
	lockPath := partLockPath(partName)
	f, err := openPartLock(lockPath)
	if err != nil {
		return nil, fmt.Errorf("updater: lock partial download: %w", err)
	}
	locked, err := filelock.TryLock(f)
	if err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("updater: lock partial download: %w", err)
	}
	if !locked {
		_ = f.Close()
		return nil, ErrDownloadInProgress
	}
	return func() { releasePartLock(f, lockPath) }, nil
}

// isPartLocked reports whether lockPath is currently held by another active
// download, removing an uncontended stale lock file when none holds it.
func tryRemoveStaleLock(lockPath string) bool {
	f, err := openPartLock(lockPath)
	if err != nil {
		return false
	}
	locked, err := filelock.TryLock(f)
	if err != nil || !locked {
		_ = f.Close()
		return false
	}
	releasePartLock(f, lockPath)
	return true
}
