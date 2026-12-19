//go:build !unix && !windows

package android

import (
	"errors"
	"os"
)

func lockFileExclusive(*os.File) error {
	return errors.New("file locking is unsupported on this platform")
}

func isLockContended(error) bool { return false }
