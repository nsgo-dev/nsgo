//go:build ios

package ios

import (
	"math"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/svgdecode"
)

// menuIconPoints is the side of the square a menu item's icon is fitted in, about what an SF Symbol takes there.
const menuIconPoints = 22

// menuDisplayScale returns s's display scale, falling back to the main screen
// before window attachment so menu icons rasterize at retina resolution.
func (s *surface) menuDisplayScale() float64 {
	var scale float64
	if s.native != 0 {
		if traits := s.native.Send(sel("traitCollection")); traits != 0 {
			scale = objc.Send[float64](traits, sel("displayScale"))
		}
	}
	if scale <= 0 {
		if screen := objc.ID(apple.Class("UIScreen")).Send(sel("mainScreen")); screen != 0 {
			scale = objc.Send[float64](screen, sel("scale"))
		}
	}
	if scale <= 0 {
		scale = 1
	}
	return scale
}

// menuImage returns the image of a menu's entry: its SF Symbol, or its icon without one the system has, or 0. The menu tints a template as it does a symbol, by its text, appearance and state, and shows any other icon in its own colors, faded when disabled.
func (s *surface) menuImage(e *driver.MenuEntry) objc.ID {
	if e.Symbol != "" {
		if img := objc.ID(apple.Class("UIImage")).Send(sel("systemImageNamed:"), apple.NSString(e.Symbol)); img != 0 {
			return img
		}
	}
	if e.Icon.Empty() {
		return 0
	}
	scale := s.menuDisplayScale()
	template := e.Icon.IsTemplate()
	mode := uiImageRenderingModeAlwaysOriginal
	if template {
		mode = uiImageRenderingModeAlwaysTemplate
	}
	alpha := menuEntryIconAlpha(e, template)
	if e.Icon.SVG != nil {
		d := &driver.Drawing{}
		e.Icon.SVG.Draw(d, driver.Size{Width: menuIconPoints, Height: menuIconPoints}, driver.RGB(0x000000))
		return drawingImageAlpha(d, menuIconPoints, scale, mode, alpha)
	}
	if fn, ok := menuBitmaps.Get(); ok {
		return fn(e.Icon, scale, mode, alpha)
	}
	return 0
}

// menuBitmap is menuImage's for an icon that is not a parsed SVG, its aspect ratio kept.
func menuBitmap(icon driver.MenuIcon, scale float64, mode int, alpha float64) objc.ID {
	side := int(math.Round(menuIconPoints * scale))
	dec := apple.DecodeMenuIcon(icon, side)
	if dec == nil {
		return 0
	}
	pix := svgdecode.FitPremultiplied(dec.Pix, dec.Width, dec.Height, side, side)
	fadePremultiplied(pix, alpha)
	cg := apple.RGBAImage(pix, side, side)
	if cg == 0 {
		return 0
	}
	defer apple.Release(cg)
	return cgUIImage(cg, scale, mode)
}
