//go:build windows

package windows

import (
	"slices"
	"testing"
)

func TestRuntimeInfo(t *testing.T) {
	got := RuntimeInfo()
	if got.Fonts.Engine != "directwrite" {
		t.Fatalf("Fonts.Engine = %q, want directwrite", got.Fonts.Engine)
	}
	if got.Fonts.UI == "" || got.Fonts.SansSerif == "" || got.Fonts.Serif == "" || got.Fonts.Monospace == "" {
		t.Fatalf("Fonts = %+v, want non-empty UI, SansSerif, Serif and Monospace", got.Fonts)
	}
	if len(got.Images) != 2 || got.Images[0].Name != "wic" || got.Images[1].Name != "imagedecode" {
		t.Fatalf("Images = %+v, want wic then imagedecode", got.Images)
	}
	if got.Images[0].Off == "" && !slices.Contains(got.Images[0].MIMETypes, "image/png") {
		t.Fatalf("wic = %+v, want image/png when active", got.Images[0])
	}
}
