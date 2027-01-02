//go:build darwin

package apple

import (
	"maps"
	"slices"
	"strings"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// RuntimeInfo reports the fonts and image decoders the backend uses (core.NativeRuntime).
func RuntimeInfo() driver.RuntimeInfo {
	var info driver.RuntimeInfo
	WithPool(func() {
		info = coreTextRuntimeInfo(resolvedFontFamily, imageIOMIMETypes())
	})
	return info
}

// resolvedFontFamily returns the CoreText family name that text with family resolves to.
func resolvedFontFamily(family string) string {
	font := buildFace(driver.Font{Family: family, Size: 12, Weight: driver.FontWeightNormal})
	if font == 0 {
		return ""
	}
	defer Release(font)
	name := ctFontCopyFamilyName(font)
	if name == 0 {
		return ""
	}
	defer Release(name)
	return strings.TrimSpace(GoString(objc.ID(name)))
}

// imageIOMIMETypes returns the media types of the uniform types ImageIO
// reads, lowercased and sorted; a type with no media type, such as a
// camera's raw format, is left out.
func imageIOMIMETypes() []string {
	ensureImageIO()
	ids := cgImageSourceCopyTypeIdentifiers()
	if ids == 0 {
		return nil
	}
	defer Release(ids)
	list, class := objc.ID(ids), UTType()
	mimes := map[string]bool{}
	for i, n := 0, int(list.Send(sel("count"))); i < n; i++ {
		t := class.Send(sel("typeWithIdentifier:"), list.Send(sel("objectAtIndex:"), i))
		if t == 0 {
			continue
		}
		if mime := strings.ToLower(GoString(t.Send(sel("preferredMIMEType")))); mime != "" {
			mimes[mime] = true
		}
	}
	return slices.Sorted(maps.Keys(mimes))
}
