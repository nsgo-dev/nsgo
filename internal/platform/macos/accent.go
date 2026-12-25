//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// systemAccentColor returns the user's chosen macOS accent color resolved in
// appearance, or 0 when System Settings is left on Multicolor (AppleAccentColor
// unset). Returning 0 for Multicolor keeps DefaultTheme on Apple's blue and
// prevents input.followAccent's NSApplication._setAccentColor: override from
// feeding back into the environment.
func systemAccentColor(appearance objc.ID) driver.Color {
	defaults := objc.ID(apple.Class("NSUserDefaults")).Send(sel("standardUserDefaults"))
	if defaults == 0 || defaults.Send(sel("objectForKey:"), apple.NSString("AppleAccentColor")) == 0 {
		return 0
	}
	return resolveControlAccentColor(appearance)
}

func resolveControlAccentColor(appearance objc.ID) driver.Color {
	var out driver.Color
	resolve := func() {
		accent := objc.ID(apple.Class("NSColor")).Send(sel("controlAccentColor"))
		if accent == 0 {
			return
		}
		srgb := objc.ID(apple.Class("NSColorSpace")).Send(sel("sRGBColorSpace"))
		c := accent.Send(sel("colorUsingColorSpace:"), srgb)
		if c == 0 {
			return
		}
		out = packSRGBOpaque(
			objc.Send[float64](c, sel("redComponent")),
			objc.Send[float64](c, sel("greenComponent")),
			objc.Send[float64](c, sel("blueComponent")),
		)
	}
	if appearance != 0 && objc.Send[bool](appearance, sel("respondsToSelector:"), sel("performAsCurrentDrawingAppearance:")) {
		blk := objcblock.New(func(_ objc.Block) { resolve() })
		appearance.Send(sel("performAsCurrentDrawingAppearance:"), blk)
		blk.Release()
	} else {
		resolve()
	}
	return out
}

func packSRGBOpaque(r, g, b float64) driver.Color {
	part := func(v float64) uint32 {
		// Rounded before the add, so arm64 cannot fuse the two and the channel matches amd64's (#6079).
		return uint32(float64(max(min(v, 1), 0)*255) + 0.5)
	}
	return driver.Color(part(r)<<24 | part(g)<<16 | part(b)<<8 | 0xff)
}
