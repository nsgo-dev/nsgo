package web

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
)

func TestDirectoryPickerMode(t *testing.T) {
	if got := directoryPickerMode(false); got != "read" {
		t.Fatalf("directoryPickerMode(false) = %q, want read", got)
	}
	if got := directoryPickerMode(true); got != "readwrite" {
		t.Fatalf("directoryPickerMode(true) = %q, want readwrite", got)
	}
}

func TestValidWebEntryName(t *testing.T) {
	valid := []string{
		"a",
		"report.pdf",
		"file with spaces.txt",
		".hidden",
		"..dots",
		"notes (1).md",
		"文档.txt",
	}
	for _, name := range valid {
		if !validWebEntryName(name) {
			t.Errorf("validWebEntryName(%q) = false, want true", name)
		}
	}
	invalid := []string{
		"",
		".",
		"..",
		"a/b",
		"/a",
		"a/",
		`a\b`,
		`\`,
		"bad\x00name",
	}
	for _, name := range invalid {
		if validWebEntryName(name) {
			t.Errorf("validWebEntryName(%q) = true, want false", name)
		}
	}
}

func TestMapFSJSError(t *testing.T) {
	cases := []struct {
		name    string
		message string
		want    error
		substr  string
	}{
		{"NotFoundError", "entry disappeared", fs.ErrNotExist, "entry disappeared"},
		{"NotAllowedError", "write denied", fs.ErrPermission, "write denied"},
		{"SecurityError", "blocked", fs.ErrPermission, "blocked"},
		{"TypeError", "Name is not allowed.", fs.ErrInvalid, "Name is not allowed."},
		{"NotSupportedError", "move unsupported", errors.ErrUnsupported, "move unsupported"},
		{"NotFoundError", "", fs.ErrNotExist, "NotFoundError"},
		{"QuotaExceededError", "disk full", nil, "disk full"},
		{"", "", nil, "file system error"},
	}
	for _, tc := range cases {
		err := mapFSJSError(tc.name, tc.message)
		if err == nil {
			t.Fatalf("mapFSJSError(%q, %q) = nil", tc.name, tc.message)
		}
		if tc.want != nil && !errors.Is(err, tc.want) {
			t.Errorf("mapFSJSError(%q, %q) = %v, want %v", tc.name, tc.message, err, tc.want)
		}
		if !strings.Contains(err.Error(), tc.substr) {
			t.Errorf("mapFSJSError(%q, %q) = %q, want substring %q", tc.name, tc.message, err.Error(), tc.substr)
		}
	}
}
