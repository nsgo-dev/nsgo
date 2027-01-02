package apple

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCoreTextRuntimeInfo(t *testing.T) {
	resolved := map[string]string{
		"":                   " .AppleSystemUIFont ",
		"sans-serif":         ".AppleSystemUIFont",
		"serif":              "Times New Roman",
		driver.FontMonospace: "Menlo",
	}
	mimes := []string{"image/gif", "image/heic", "image/jpeg", "image/png"}
	got := coreTextRuntimeInfo(func(family string) string { return resolved[family] }, mimes)
	if got.Fonts.Engine != "coretext" {
		t.Fatalf("Engine = %q, want coretext", got.Fonts.Engine)
	}
	if got.Fonts.UI != ".AppleSystemUIFont" || got.Fonts.SansSerif != ".AppleSystemUIFont" ||
		got.Fonts.Serif != "Times New Roman" || got.Fonts.Monospace != "Menlo" {
		t.Fatalf("Fonts = %+v", got.Fonts)
	}
	if len(got.Images) != 2 || got.Images[0].Name != "imageio" || got.Images[1].Name != "svgdecode" {
		t.Fatalf("Images = %+v, want imageio then svgdecode", got.Images)
	}
	if !slices.Equal(got.Images[0].MIMETypes, mimes) {
		t.Fatalf("imageio MIMETypes = %v, want %v", got.Images[0].MIMETypes, mimes)
	}
	if !slices.Equal(got.Images[1].MIMETypes, []string{"image/svg+xml"}) {
		t.Fatalf("svgdecode MIMETypes = %v", got.Images[1].MIMETypes)
	}

	// Empty sans-serif falls back to the UI family.
	fallback := coreTextRuntimeInfo(func(family string) string {
		if family == "" {
			return ".SFCompactText"
		}
		return ""
	}, nil)
	if fallback.Fonts.UI != ".SFCompactText" || fallback.Fonts.SansSerif != ".SFCompactText" {
		t.Fatalf("fallback Fonts = %+v", fallback.Fonts)
	}
}
