package web

import (
	"slices"
	"testing"
)

func TestBrowserRuntimeInfoLogic(t *testing.T) {
	fonts := browserFontRuntime()
	if fonts.Engine != "browser" || fonts.UI != fontFamily || fonts.SansSerif != fontFamily ||
		fonts.Serif != "serif" || fonts.Monospace != monospaceFamily {
		t.Fatalf("browserFontRuntime() = %+v", fonts)
	}

	noDoc := browserImageDecoders(false, nil)
	if len(noDoc) != 1 || noDoc[0].Name != "browser" || noDoc[0].Off != "no document" || len(noDoc[0].MIMETypes) != 0 {
		t.Fatalf("browserImageDecoders(false) = %+v", noDoc)
	}

	withWebP := browserImageDecoders(true, func(mime string) bool { return mime == "image/webp" })
	if len(withWebP) != 1 || withWebP[0].Name != "browser" || withWebP[0].Off != "" {
		t.Fatalf("browserImageDecoders(true) = %+v", withWebP)
	}
	if !slices.IsSorted(withWebP[0].MIMETypes) {
		t.Fatalf("MIMETypes not sorted: %v", withWebP[0].MIMETypes)
	}
	for _, want := range []string{"image/bmp", "image/gif", "image/jpeg", "image/png", "image/svg+xml", "image/webp", "image/x-icon"} {
		if !slices.Contains(withWebP[0].MIMETypes, want) {
			t.Errorf("MIMETypes %v missing %s", withWebP[0].MIMETypes, want)
		}
	}
	if slices.Contains(withWebP[0].MIMETypes, "image/avif") {
		t.Errorf("MIMETypes %v unexpectedly includes image/avif", withWebP[0].MIMETypes)
	}
}
