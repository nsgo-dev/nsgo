package web

import (
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// fontFamily is the CSS stack of the system UI font. It lives outside the
// js/wasm files so RuntimeInfo logic can be tested on any host.
const fontFamily = `system-ui, -apple-system, "Segoe UI", Roboto, sans-serif`

func browserFontRuntime() driver.FontRuntime {
	return driver.FontRuntime{
		Engine:    "browser",
		UI:        fontFamily,
		SansSerif: fontFamily,
		Serif:     "serif",
		Monospace: monospaceFamily,
	}
}

func browserImageDecoders(hasDocument bool, canEncode func(mime string) bool) []driver.ImageDecoder {
	if !hasDocument {
		return []driver.ImageDecoder{{Name: "browser", Off: "no document"}}
	}
	mimes := []string{
		"image/bmp",
		"image/gif",
		"image/jpeg",
		"image/png",
		"image/svg+xml",
		"image/x-icon",
	}
	if canEncode != nil {
		for _, extra := range []string{"image/webp", "image/avif"} {
			if canEncode(extra) {
				mimes = append(mimes, extra)
			}
		}
	}
	slices.Sort(mimes)
	return []driver.ImageDecoder{{Name: "browser", MIMETypes: mimes}}
}
