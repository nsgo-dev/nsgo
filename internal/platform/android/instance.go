package android

import (
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/internal/filelock"
	"github.com/nsgo-dev/nsgo/internal/logging"
)

const instanceLockFile = ".nsgo.instance.lock"

// strictInstanceWait is how long a strict claim keeps retrying a held lock before refusing to start. NsgoEngine.startExclusive starts the next process once destroy has waited at most 1.5 s for the previous one to exit, so a process the system has not yet reaped after its forced kill can still hold the lock for a moment; the wait outlasts that handoff instead of leaving the app the user just opened without an engine.
var strictInstanceWait = 3 * time.Second

// strictInstanceRetry is the interval between claims while the lock is held.
const strictInstanceRetry = 50 * time.Millisecond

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

// claimStrictInstance claims an exclusive lock in dir (NSGO_DATA_DIR) for an app configured with single_instance: strict, retrying for strictInstanceWait while another process holds it. If dir is empty, cannot be prepared, or the lock stays held, it logs why and returns (nil, false) so the caller refuses to start.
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
	deadline := time.Now().Add(strictInstanceWait)
	for {
		ok, err := filelock.TryLock(f)
		if err != nil {
			_ = f.Close()
			logging.Errorf("nsgo: not starting without the lock single_instance: strict asks for: %v", err)
			return nil, false
		}
		if ok {
			return &instanceLock{file: f}, true
		}
		if !time.Now().Before(deadline) {
			_ = f.Close()
			logging.Infof("nsgo: not starting, as another copy of the app is running (single_instance: strict)")
			return nil, false
		}
		time.Sleep(strictInstanceRetry)
	}
}
