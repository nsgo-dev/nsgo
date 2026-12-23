package moduletest

import (
	"go/build"
	"path/filepath"
	"slices"
	"testing"
)

// TestPuregoLinksACgoRuntime checks that internal/purego brings in a C runtime on Android arm64 whether cgo is off (its subset with fakecgo) or on through build.cgo (upstream purego, which imports runtime/cgo), and that with cgo it adds none of the subset's assembly, whose global symbols collide with upstream purego's.
func TestPuregoLinksACgoRuntime(t *testing.T) {
	dir := filepath.Join(moduleRoot, "internal", "purego")
	for _, tc := range []struct {
		cgo  bool
		want string
	}{
		{false, "github.com/nsgo-dev/nsgo/internal/purego/internal/fakecgo"},
		{true, "github.com/ebitengine/purego"},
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
		if tc.cgo && len(bp.SFiles) > 0 {
			t.Errorf("cgo=true: internal/purego assembles %v, want upstream purego's alone", bp.SFiles)
		}
	}
}
