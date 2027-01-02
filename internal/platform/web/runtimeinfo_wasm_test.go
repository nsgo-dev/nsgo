//go:build js && wasm

package web

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestNativeRuntimeWeb(t *testing.T) {
	got := RuntimeInfo()
	if got.Fonts.Engine != "browser" {
		t.Fatalf("Fonts.Engine = %q, want browser", got.Fonts.Engine)
	}
	if got.Fonts.UI == "" || got.Fonts.SansSerif == "" || got.Fonts.Serif == "" || got.Fonts.Monospace == "" {
		t.Fatalf("Fonts = %+v, want non-empty UI, SansSerif, Serif and Monospace", got.Fonts)
	}
	if len(got.Images) != 1 || got.Images[0].Name != "browser" || got.Images[0].Off != "" {
		t.Fatalf("Images = %+v, want active browser decoder", got.Images)
	}
	if !slices.IsSorted(got.Images[0].MIMETypes) {
		t.Fatalf("browser MIMETypes %v are not sorted", got.Images[0].MIMETypes)
	}
	for _, want := range []string{"image/png", "image/jpeg", "image/gif", "image/svg+xml", "image/webp"} {
		if !slices.Contains(got.Images[0].MIMETypes, want) {
			t.Errorf("browser MIMETypes %v lack %s", got.Images[0].MIMETypes, want)
		}
	}

	// Verify core.NativeRuntime is wired through the test host.
	viaCore := core.NativeRuntime()
	if viaCore.Fonts != got.Fonts || len(viaCore.Images) != len(got.Images) ||
		!slices.Equal(viaCore.Images[0].MIMETypes, got.Images[0].MIMETypes) {
		t.Fatalf("core.NativeRuntime() = %+v, want %+v", viaCore, got)
	}
}
