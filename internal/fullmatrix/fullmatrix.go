// Package fullmatrix says whether a run builds NSGo's whole matrix of targets and build tags, or only this machine's own.
//
// A local run of NSGo's tests and of nsgo check builds for this machine's GOOS and GOARCH with the default tags, so it compiles core and its dependents once. The builds for other targets and tag combinations, such as the link tests' and the dev client's vet for Android, Windows and the web, run in CI, which sets CI, or wherever NSGO_FULL_MATRIX is 1.
package fullmatrix

import (
	"os"
	"runtime"
	"strconv"
)

// Env names the variable that turns the full matrix on (1) or off (0); unset, CI decides.
const Env = "NSGO_FULL_MATRIX"

// On reports whether this run builds the full matrix: NSGO_FULL_MATRIX as a boolean, or, unset or unreadable, whether CI is set.
func On() bool {
	if on, err := strconv.ParseBool(os.Getenv(Env)); err == nil {
		return on
	}
	return os.Getenv("CI") != ""
}

// Local reports whether a build for goos and goarch with tags, comma-separated, is one a local run makes: this machine's target, with no tags.
func Local(goos, goarch, tags string) bool {
	return goos == runtime.GOOS && goarch == runtime.GOARCH && tags == ""
}

// T is the part of testing.TB that Skip takes, so this package does not link testing into nsgo.
type T interface {
	Helper()
	Skipf(format string, args ...any)
}

// Skip skips t unless the full matrix is on, saying it builds what.
func Skip(t T, what string) {
	if !On() {
		t.Helper()
		t.Skipf("builds %s, which only the full matrix does; set %s=1 to run it", what, Env)
	}
}
