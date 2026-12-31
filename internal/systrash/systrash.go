// Package systrash moves files and folders to the user's recoverable Trash or
// Recycle Bin without requiring a running UI or core.Scope. Both
// desktop.MoveToTrash and the desktop backends call it so scoped and scopeless
// trash operations share one implementation.
package systrash

import (
	"errors"
	"os"
	"path/filepath"
)

// ErrNoTrash reports that the item's volume has no Trash or Recycle Bin, or
// that its Recycle Bin would not keep the item, leaving the item in place.
var ErrNoTrash = errors.New("systrash: the volume has no trash")

// Move moves the file or folder at path to the user's recoverable Trash or
// Recycle Bin, blocking until the system finishes. It never deletes permanently:
// when the item cannot be recycled, it leaves the item in place and returns
// ErrNoTrash. It returns the item's path in the trash where the platform
// reports it (macOS and Windows), and "" elsewhere (Linux).
func Move(path string) (string, error) {
	if !supported {
		return "", errUnsupported
	}
	if path == "" {
		return "", errors.New("desktop: a path is required")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(abs); err != nil {
		return "", err
	}
	return move(abs)
}
