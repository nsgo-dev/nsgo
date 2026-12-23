package main

import (
	"os"
	"strings"
	"testing"
)

// goFlagsWith is GOFLAGS with flags after the ones the tests run with, as a test's go commands take it: the run's own, such as -trimpath, keep them in the build cache the run uses, and a later flag replaces an earlier one, as -tags and -mod do.
func goFlagsWith(flags ...string) string {
	return strings.TrimSpace(os.Getenv("GOFLAGS") + " " + strings.Join(flags, " "))
}

func TestGoFlagsWithAppends(t *testing.T) {
	t.Setenv("GOFLAGS", "-trimpath")
	if got := goFlagsWith("-mod=mod", "-modcacherw"); got != "-trimpath -mod=mod -modcacherw" {
		t.Errorf("goFlagsWith = %q", got)
	}
	if got := goFlagsWith(); got != "-trimpath" {
		t.Errorf("goFlagsWith() = %q", got)
	}
	t.Setenv("GOFLAGS", "")
	if got := goFlagsWith("-mod=mod"); got != "-mod=mod" {
		t.Errorf("goFlagsWith without GOFLAGS = %q", got)
	}
}
