package web

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
)

// This file builds on every system so host tests can verify web File System
// Access API picker modes, entry-name validation, and DOMException error
// mapping without a browser.

// directoryPickerMode returns the showDirectoryPicker mode for write.
func directoryPickerMode(write bool) string {
	if write {
		return "readwrite"
	}
	return "read"
}

// validWebEntryName reports whether name is a single valid entry name for the
// File System Access API (matching the WHATWG File System valid file name
// rules and rejecting NUL bytes).
func validWebEntryName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	return !strings.ContainsAny(name, "/\\\x00")
}

// mapFSJSError maps a DOMException or JS error name and message from the File
// System Access API to an idiomatic Go fs/errors error while preserving the
// browser message.
func mapFSJSError(name, message string) error {
	msg := strings.TrimSpace(message)
	if msg == "" {
		msg = strings.TrimSpace(name)
	}
	if msg == "" {
		msg = "file system error"
	}
	switch name {
	case "NotFoundError":
		return fmt.Errorf("%s: %w", msg, fs.ErrNotExist)
	case "NotAllowedError", "SecurityError":
		return fmt.Errorf("%s: %w", msg, fs.ErrPermission)
	case "TypeError":
		return fmt.Errorf("%s: %w", msg, fs.ErrInvalid)
	case "NotSupportedError":
		return fmt.Errorf("%s: %w", msg, errors.ErrUnsupported)
	default:
		return errors.New(msg)
	}
}
