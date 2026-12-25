package main

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

// outputStem returns a Windows-safe file stem derived from an app's display
// name so cross-platform packaged outputs (output directories, Windows
// executables/installers, Linux binaries/packages, Android packages, and TUI
// binaries) have identical safe paths on every host while the app's display
// name stays verbatim in manifests, metadata, and UI.
//
// It drops characters Windows forbids (< > : " / \ | ? *) and ASCII control
// characters, trims trailing dots and spaces, prefixes "_" for Windows
// reserved device names (CON, PRN, AUX, NUL, CONIN$, CONOUT$, COM1-9, LPT1-9,
// and their superscript forms), and falls back to "App" when nothing remains.
func outputStem(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	for _, r := range name {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(`<>:"/\|?*`, r) {
			continue
		}
		b.WriteRune(r)
	}
	stem := strings.TrimRight(b.String(), ". ")
	if stem == "" || stem == "." || stem == ".." {
		return "App"
	}
	if isWindowsReservedDeviceName(stem) {
		return "_" + stem
	}
	return stem
}

func (p *project) outputStem() string {
	return outputStem(p.Name)
}

// isWindowsReservedDeviceName reports whether Windows treats name as a
// reserved device name (CON, PRN, AUX, NUL, CONIN$, CONOUT$, COM1-COM9,
// LPT1-LPT9, and the ISO-8859-1 superscript ports COM¹-COM³, LPT¹-LPT³):
// the part before the first dot, ignoring case and trailing spaces, names
// the device whatever extension follows.
func isWindowsReservedDeviceName(name string) bool {
	stem, _, _ := strings.Cut(name, ".")
	stem = strings.ToUpper(strings.TrimRight(stem, " "))
	switch stem {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	for _, prefix := range []string{"COM", "LPT"} {
		rest, ok := strings.CutPrefix(stem, prefix)
		if !ok {
			continue
		}
		switch rest {
		case "1", "2", "3", "4", "5", "6", "7", "8", "9", "\u00b9", "\u00b2", "\u00b3":
			return true
		}
	}
	return false
}

// validateWindowsSegment refuses a single path component that Windows cannot
// materialize as a file or directory name.
func validateWindowsSegment(part string) error {
	if part == "" || part == "." || part == ".." {
		return fmt.Errorf("invalid Windows file name %q", part)
	}
	if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
		return fmt.Errorf("Windows file name %q must not end with a dot or space", part)
	}
	for _, r := range part {
		if r < 0x20 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return fmt.Errorf("Windows file name %q contains a character Windows forbids", part)
		}
	}
	if isWindowsReservedDeviceName(part) {
		return fmt.Errorf("Windows file name %q is a reserved Windows device name", part)
	}
	return nil
}

// validateWindowsFileName validates a single Windows file name (no separators).
func validateWindowsFileName(name string) error {
	if strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("Windows file name %q must not contain path separators", name)
	}
	return validateWindowsSegment(name)
}

// validateWindowsPath validates a slash- or backslash-separated relative path
// for a Windows package.
func validateWindowsPath(rel string) error {
	slash := strings.ReplaceAll(rel, `\`, "/")
	if !fs.ValidPath(slash) || slash == "." {
		return fmt.Errorf("invalid Windows packaged path %q", rel)
	}
	for part := range strings.SplitSeq(slash, "/") {
		if err := validateWindowsSegment(part); err != nil {
			return fmt.Errorf("packaged path %q: %w", rel, err)
		}
	}
	return nil
}

// validateWindowsDir walks dir and refuses any packaged file or directory name
// that Windows cannot represent (reserved device names, forbidden characters,
// trailing dots/spaces, or case-insensitive collisions).
func validateWindowsDir(dir string, skip func(rel string) bool) error {
	seen := map[string]string{}
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == dir {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		slash := filepath.ToSlash(rel)
		if skip != nil && skip(slash) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if err := validateWindowsPath(slash); err != nil {
			return err
		}
		key := strings.ToLower(slash)
		if prev, dup := seen[key]; dup {
			return fmt.Errorf("Windows package paths %q and %q collide on Windows", prev, slash)
		}
		seen[key] = slash
		return nil
	})
}
