package android

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/logging"
)

const instanceLockFile = ".nsgo.instance.lock"

// instanceLock holds an exclusive advisory file lock on NSGO_DATA_DIR for single_instance: strict.
type instanceLock struct {
	file *os.File
	once sync.Once
}

// Close releases the exclusive file lock without unlinking the lock file (removing it would let another process lock a new inode at the same path).
func (l *instanceLock) Close() {
	if l == nil {
		return
	}
	l.once.Do(func() {
		_ = l.file.Close()
	})
}

// claimStrictInstance claims an exclusive non-blocking lock in dir (NSGO_DATA_DIR) for an app configured with single_instance: strict.
// If dir is empty, cannot be prepared, or another process holds the lock, it logs why and returns (nil, false) so the caller refuses to start.
func claimStrictInstance(dir string) (*instanceLock, bool) {
	if dir == "" {
		logging.Errorf("nsgo: not starting without the lock single_instance: strict asks for: NSGO_DATA_DIR is not set")
		return nil, false
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		logging.Errorf("nsgo: not starting without the lock single_instance: strict asks for: %v", err)
		return nil, false
	}
	f, err := os.OpenFile(filepath.Join(dir, instanceLockFile), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		logging.Errorf("nsgo: not starting without the lock single_instance: strict asks for: %v", err)
		return nil, false
	}
	if err := lockFileExclusive(f); err != nil {
		_ = f.Close()
		if isLockContended(err) {
			logging.Infof("nsgo: not starting, as another copy of the app is running (single_instance: strict)")
		} else {
			logging.Errorf("nsgo: not starting without the lock single_instance: strict asks for: %v", err)
		}
		return nil, false
	}
	return &instanceLock{file: f}, true
}
