package moduletest

import (
	"go/build"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/fullmatrix"
)

func TestMain(m *testing.M) {
	finish := fullmatrix.Guard()
	// Test binaries built with -trimpath clear runtime.GOROOT(), leaving
	// build.Default.GOROOT empty so go/importer's "source" importer cannot
	// locate the standard library or module packages. Populate it before any
	// parallel test reads build.Default.
	if build.Default.GOROOT == "" {
		if out, err := exec.Command("go", "env", "GOROOT").Output(); err == nil {
			if root := strings.TrimSpace(string(out)); root != "" {
				build.Default.GOROOT = root
			}
		}
	}
	os.Exit(finish(m.Run()))
}
