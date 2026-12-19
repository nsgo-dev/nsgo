package moduletest

import (
	"go/build"
	"path/filepath"
	"slices"
	"testing"
)

// TestPuregoLinksACgoRuntime checks that internal/purego brings in a C runtime on Android arm64 whether cgo is off (fakecgo) or on through build.cgo (runtime/cgo), as an app with no C of its own links neither otherwise.
func TestPuregoLinksACgoRuntime(t *testing.T) {
	dir := filepath.Join(moduleRoot, "internal", "purego")
	for _, tc := range []struct {
		cgo  bool
		want string
	}{
		{false, "github.com/nsgo-dev/nsgo/internal/purego/internal/fakecgo"},
		{true, "runtime/cgo"},
	} {
		ctx := build.Default
		ctx.GOOS = "android"
		ctx.GOARCH = "arm64"
		ctx.CgoEnabled = tc.cgo
		ctx.BuildTags = nil
		bp, err := ctx.ImportDir(dir, 0)
		if err != nil {
			t.Fatalf("cgo=%v: %v", tc.cgo, err)
		}
		if !slices.Contains(bp.Imports, tc.want) {
			t.Errorf("cgo=%v: internal/purego imports %v, want %s", tc.cgo, bp.Imports, tc.want)
		}
	}
}
