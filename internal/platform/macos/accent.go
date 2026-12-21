//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// systemAccentColor returns the user's chosen macOS accent color resolved in
// appearance, or 0 when System Settings is left on Multicolor (AppleAccentColor
// unset). Returning 0 for Multicolor keeps DefaultTheme on Apple's blue and
// prevents input.followAccent's NSApplication._setAccentColor: override from
// feeding back into the environment.
func systemAccentColor(appearance objc.ID) driver.Color {
	defaults := ffi.GetID(objc.ID(apple.Class("NSUserDefaults")), sel("standardUserDefaults"))
	if defaults == 0 || ffi.GetIDOfID(defaults, sel("objectForKey:"), apple.NSString("AppleAccentColor")) == 0 {
		return 0
	}
	return resolveControlAccentColor(appearance)
}

func resolveControlAccentColor(appearance objc.ID) driver.Color {
	var out driver.Color
	resolve := func() {
		accent := ffi.GetID(objc.ID(apple.Class("NSColor")), sel("controlAccentColor"))
		if accent == 0 {
			return
		}
		srgb := ffi.GetID(objc.ID(apple.Class("NSColorSpace")), sel("sRGBColorSpace"))
		c := ffi.GetIDOfID(accent, sel("colorUsingColorSpace:"), srgb)
		if c == 0 {
			return
		}
		out = packSRGBOpaque(
			ffi.GetFloat(c, sel("redComponent")),
			ffi.GetFloat(c, sel("greenComponent")),
			ffi.GetFloat(c, sel("blueComponent")),
		)
	}
	if appearance != 0 && ffi.GetBoolOfSel(appearance, sel("respondsToSelector:"), sel("performAsCurrentDrawingAppearance:")) {
		blk := objcblock.New(func(_ objc.Block) { resolve() })
		ffi.SendBlock(appearance, sel("performAsCurrentDrawingAppearance:"), blk)
		ffi.BlockRelease(blk)
	} else {
		resolve()
	}
	return out
}

func packSRGBOpaque(r, g, b float64) driver.Color {
	part := func(v float64) uint32 {
		return uint32(max(min(v, 1), 0)*255 + 0.5)
	}
	return driver.Color(part(r)<<24 | part(g)<<16 | part(b)<<8 | 0xff)
}
