//go:build linux && !android

package linux

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// atlasColorParts splits a sprite's Color into an opaque RGB tint (0xffffffff
// when white or zero) and an opacity factor in [0, 1].
func atlasColorParts(c driver.Color) (rgbTint driver.Color, alpha float64) {
	if c == 0 {
		return 0xffffffff, 1
	}
	a := c & 0xff
	if a == 0 {
		return 0xffffffff, 0
	}
	return c | 0xff, float64(a) / 255
}

func (p *canvasPlayer) atlas(op *driver.DrawOp) {
	imgSrc := p.drawing.Image(op)
	sprites := p.drawing.AtlasSprites(op)
	if imgSrc == nil || len(sprites) == 0 {
		return
	}
	if imgSrc.Offscreen != nil {
		p.atlasImages(op, sprites)
		return
	}
	slot := p.canvasImage(*imgSrc)
	if slot == nil || slot.pic == nil {
		p.waited = p.waited || (slot != nil && slot.load != nil)
		return
	}
	src := slot.surfaceOf(0)
	nat := natural(slot)
	if src == 0 || nat.Width <= 0 {
		return
	}
	makePattern := func(surf uintptr) uintptr {
		pat := ffi.CairoPatternCreateForSurface(surf)
		ffi.CairoPatternSetExtend(pat, 3) // CAIRO_EXTEND_PAD
		if op.Sampling == driver.ImageSamplingNearest {
			const cairoFilterNearest = 3
			ffi.CairoPatternSetFilter(pat, cairoFilterNearest)
		}
		return pat
	}
	pattern := makePattern(src)
	defer ffi.CairoPatternDestroy(pattern)

	type tintedPat struct {
		surface uintptr
		pattern uintptr
		owned   bool
	}
	var tintedPatterns map[driver.Color]tintedPat
	defer func() {
		for _, tp := range tintedPatterns {
			ffi.CairoPatternDestroy(tp.pattern)
			if tp.owned {
				ffi.CairoSurfaceDestroy(tp.surface)
			}
		}
	}()

	cr := p.cr
	path := ffi.CairoCopyPath(cr)
	k := float64(slot.pic.width) / float64(nat.Width)
	for _, sprite := range sprites {
		rgbTint, spriteAlpha := atlasColorParts(sprite.Color)
		if spriteAlpha == 0 {
			continue
		}
		pat := pattern
		if rgbTint != 0xffffffff {
			tp, ok := tintedPatterns[rgbTint]
			if !ok {
				var surf uintptr
				var owned bool
				if slot.canvasTint != 0 && slot.canvasTintColor == rgbTint {
					surf = slot.canvasTint
				} else {
					surf = slot.pic.makeSurface(rgbTint, true)
					owned = true
				}
				if surf == 0 {
					continue
				}
				tp = tintedPat{surface: surf, pattern: makePattern(surf), owned: owned}
				if tintedPatterns == nil {
					tintedPatterns = map[driver.Color]tintedPat{}
				}
				tintedPatterns[rgbTint] = tp
			}
			pat = tp.pattern
		}
		ffi.CairoSave(cr)
		t := sprite.Transform
		m := cairoMatrix{xx: float64(t.A), yx: float64(t.B), xy: float64(t.C), yy: float64(t.D), x0: float64(t.TX), y0: float64(t.TY)}
		cairoTransform(cr, &m)
		b := sprite.Rect
		ffi.CairoNewPath(cr)
		ffi.CairoRectangle(cr, 0, 0, float64(b.Size.Width), float64(b.Size.Height))
		source := cairoMatrix{xx: k, yy: k, x0: k * float64(b.Origin.X), y0: k * float64(b.Origin.Y)}
		cairoPatternSetMatrix(pat, &source)
		p.shadowed(func(cr uintptr) {
			ffi.CairoSave(cr)
			ffi.CairoClip(cr)
			ffi.CairoSetSource(cr, pat)
			ffi.CairoPaintWithAlpha(cr, p.st.alpha*spriteAlpha)
			ffi.CairoRestore(cr)
		})
		ffi.CairoRestore(cr)
	}
	ffi.CairoNewPath(cr)
	ffi.CairoAppendPath(cr, path)
	ffi.CairoPathDestroy(path)
}

// atlasImages draws each sprite as the DrawImageFrom it stands for, for sources the shared pattern does not cover: offscreen drawings.
func (p *canvasPlayer) atlasImages(op *driver.DrawOp, sprites driver.AtlasSprites) {
	alpha := p.st.alpha
	for _, sprite := range sprites {
		rgbTint, spriteAlpha := atlasColorParts(sprite.Color)
		if spriteAlpha == 0 {
			continue
		}
		t, b := sprite.Transform, sprite.Rect
		m := cairoMatrix{xx: float64(t.A), yx: float64(t.B), xy: float64(t.C), yy: float64(t.D), x0: float64(t.TX), y0: float64(t.TY)}
		ffi.CairoSave(p.cr)
		cairoTransform(p.cr, &m)
		p.st.alpha = alpha * spriteAlpha
		w, h := float32(b.Size.Width), float32(b.Size.Height)
		p.image(&driver.DrawOp{Kind: driver.DrawImage, ImageIndex: op.ImageIndex, Sampling: op.Sampling,
			Tinted: rgbTint != 0xffffffff, Color: rgbTint, W: w, H: h,
			X1: float32(b.Origin.X), Y1: float32(b.Origin.Y), X2: w, Y2: h})
		ffi.CairoRestore(p.cr)
	}
	p.st.alpha = alpha
}
