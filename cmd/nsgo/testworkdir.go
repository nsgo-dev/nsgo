package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
)

// testWorkSlots is how many runs in one workspace hold a fixed work directory at once; a run past them takes a new directory of its own.
const testWorkSlots = 4

// testWorkDir is the work directory nsgo test gives go test and its tests as GOTMPDIR for the project in dir, and what releases it. It lies under gotmpdir, the GOTMPDIR the user chose, such as one off a noexec /tmp, or, when that is empty, under the user's cache directory, which no other user writes.
//
// The directory is the same for every run in a workspace, as Go's test cache counts the GOTMPDIR that t.TempDir reads, so a random one would rerun every test that calls it. A lock keeps the runs of one workspace apart, each in a slot of its own, and the directory is emptied as a run takes it and when it releases it, since a fail-fast run kills go test before it can remove what it made.
func testWorkDir(gotmpdir, dir string) (string, func(), error) {
	if base, err := testWorkBase(gotmpdir, dir); err == nil {
		for slot := range testWorkSlots {
			work := base
			if slot > 0 {
				work += "-" + strconv.Itoa(slot)
			}
			release, ok, err := takeTestWorkDir(work)
			if err != nil {
				break
			}
			if ok {
				return work, release, nil
			}
		}
	}
	work, err := os.MkdirTemp(gotmpdir, "nsgo-test-work-")
	if err != nil {
		return "", nil, err
	}
	return work, func() { os.RemoveAll(work) }, nil
}

// testWorkBase is the path of the first slot of dir's work directory: under gotmpdir, or the user's cache directory, named for the module dir is in.
func testWorkBase(gotmpdir, dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(moduleRootOf(abs)))
	name := "nsgo-test-" + hex.EncodeToString(sum[:8])
	if gotmpdir != "" {
		return filepath.Join(gotmpdir, name), nil
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cache, "nsgo", "test", name), nil
}

// takeTestWorkDir locks the work directory work, through a file beside it, and empties it; ok is false when another run holds it.
func takeTestWorkDir(work string) (release func(), ok bool, err error) {
	if err := os.MkdirAll(filepath.Dir(work), 0o700); err != nil {
		return nil, false, err
	}
	f, err := os.OpenFile(work+".lock", os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, false, err
	}
	if locked, err := tryLockFile(f); err != nil || !locked {
		f.Close()
		return nil, false, err
	}
	unlock := func() {
		unlockFile(f)
		f.Close()
	}
	if err := emptyDir(work); err != nil {
		unlock()
		return nil, false, err
	}
	return func() {
		emptyDir(work)
		unlock()
	}, true, nil
}

// emptyDir makes dir, private to the user, and removes what it holds.
func emptyDir(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
			return err
		}
	}
	return nil
}
