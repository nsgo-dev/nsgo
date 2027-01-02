//go:build android || nsgoandroidhost

package android

import (
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// RuntimeInfo reports the fonts and image decoders the backend uses (core.NativeRuntime):
// Android's text/typeface families, the runtime's ImageDecoder and its supported types, and svgdecode.
func RuntimeInfo() driver.RuntimeInfo {
	var list *decoderList
	var listErr error
	s := imageDecodes.surface.Load()
	canDecode := s != nil && s.protocolFeatures.Load()&featImageDecode != 0
	if canDecode || decoderLists.surface.Load() != nil {
		list, listErr = runtimeDecoders()
	}

	fonts := driver.FontRuntime{
		Engine:    "android",
		UI:        "sans-serif",
		SansSerif: "sans-serif",
		Serif:     "serif",
		Monospace: "monospace",
	}
	if list != nil {
		if list.fonts.UI != "" {
			fonts.UI = list.fonts.UI
		}
		if list.fonts.SansSerif != "" {
			fonts.SansSerif = list.fonts.SansSerif
		}
		if list.fonts.Serif != "" {
			fonts.Serif = list.fonts.Serif
		}
		if list.fonts.Monospace != "" {
			fonts.Monospace = list.fonts.Monospace
		}
	}

	d := driver.ImageDecoder{Name: "imagedecoder"}
	if !canDecode {
		d.Off = errRuntimeLacks.Error()
	} else if listErr != nil {
		d.Off = listErr.Error()
	} else {
		d.MIMETypes = slices.Clone(list.images)
	}
	return driver.RuntimeInfo{
		Fonts: fonts,
		Images: []driver.ImageDecoder{
			d,
			{Name: "svgdecode", MIMETypes: []string{"image/svg+xml"}},
		},
	}
}
