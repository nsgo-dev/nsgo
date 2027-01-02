//go:build darwin

package apple

import (
	"slices"
	"testing"
)

func TestImageIOMIMETypes(t *testing.T) {
	var mimes []string
	WithPool(func() { mimes = imageIOMIMETypes() })
	for _, want := range []string{"image/png", "image/jpeg", "image/gif", "image/heic", "image/tiff"} {
		if !slices.Contains(mimes, want) {
			t.Errorf("ImageIO MIME types %v lack %s", mimes, want)
		}
	}
	if !slices.IsSorted(mimes) {
		t.Errorf("ImageIO MIME types %v are not sorted", mimes)
	}
}

func TestRuntimeInfo(t *testing.T) {
	got := RuntimeInfo()
	if got.Fonts.Engine != "coretext" {
		t.Fatalf("Fonts.Engine = %q, want coretext", got.Fonts.Engine)
	}
	if got.Fonts.UI == "" || got.Fonts.SansSerif == "" || got.Fonts.Serif == "" || got.Fonts.Monospace == "" {
		t.Fatalf("Fonts = %+v, want non-empty UI, SansSerif, Serif and Monospace", got.Fonts)
	}
	if len(got.Images) != 2 || got.Images[0].Name != "imageio" || got.Images[1].Name != "svgdecode" {
		t.Fatalf("Images = %+v, want imageio then svgdecode", got.Images)
	}
	if !slices.Contains(got.Images[0].MIMETypes, "image/png") || got.Images[0].Off != "" {
		t.Fatalf("imageio = %+v, want active with image/png", got.Images[0])
	}
	if !slices.Equal(got.Images[1].MIMETypes, []string{"image/svg+xml"}) {
		t.Fatalf("svgdecode = %+v, want image/svg+xml", got.Images[1])
	}
}
