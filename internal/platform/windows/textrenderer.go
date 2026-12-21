//go:build windows

package windows

import (
	"sync"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

// hiddenEffect is an immortal IUnknown sentinel set as the drawing effect on hidden spans: DirectWrite splits runs at its edges, and textRenderer skips every glyph run carrying it so glyphs, color emoji and shadows are never drawn.
type hiddenEffect struct{ vtbl *[3]uintptr }

var (
	hiddenEffectVtbl [3]uintptr
	hiddenEffectObj  = hiddenEffect{vtbl: &hiddenEffectVtbl}
)

func (h *hiddenEffect) ptr() uintptr { return uintptr(unsafe.Pointer(h)) }

func hiddenEffectQueryInterface(h *hiddenEffect, iid *guid, out *unsafe.Pointer) uintptr {
	if *iid == iidUnknown {
		*out = unsafe.Pointer(h)
		return sOK
	}
	*out = nil
	return eNoInterface
}

func hiddenEffectKeep(*hiddenEffect) uintptr { return 1 }

// textRange is a UTF-16 range on an IDWriteTextLayout.
type textRange struct{ start, length uint32 }

// textDrawContext is passed as clientDrawingContext to IDWriteTextLayout::Draw.
type textDrawContext struct {
	shifts       map[*comObject]float32
	dc           *comObject
	defaultBrush *comObject
	layerBrush   *comObject
	scale        float32
	colorFont    bool
	shadow       bool
}

// textRenderer is an immortal IDWriteTextRenderer used for layouts with hidden spans: it skips any glyph run carrying hiddenEffect and draws the rest (translating color glyph runs when colorFont is set).
type textRenderer struct{ vtbl *[10]uintptr }

var (
	textRendererVtbl [10]uintptr
	textRendererObj  = textRenderer{vtbl: &textRendererVtbl}

	theDWriteFactory2 = sync.OnceValue(func() *comObject {
		f := dwriteFactory()
		if f == nil {
			return nil
		}
		return f.query(&iidDWriteFactory2)
	})
)

func init() {
	hiddenEffectVtbl = [3]uintptr{
		ffi.HiddenEffectQueryInterface(func(a0 unsafe.Pointer, a1 unsafe.Pointer, a2 *unsafe.Pointer) uintptr {
			return hiddenEffectQueryInterface((*hiddenEffect)(a0), (*guid)(a1), a2)
		}),
		ffi.HiddenEffectKeep(func(a0 unsafe.Pointer) uintptr { return hiddenEffectKeep((*hiddenEffect)(a0)) }),
		ffi.HiddenEffectKeep(func(a0 unsafe.Pointer) uintptr { return hiddenEffectKeep((*hiddenEffect)(a0)) }),
	}
	textRendererVtbl = [10]uintptr{
		ffi.TextRendererQueryInterface(func(a0 unsafe.Pointer, a1 unsafe.Pointer, a2 *unsafe.Pointer) uintptr {
			return textRendererQueryInterface((*textRenderer)(a0), (*guid)(a1), a2)
		}),
		ffi.TextRendererKeep(func(a0 unsafe.Pointer) uintptr { return textRendererKeep((*textRenderer)(a0)) }),
		ffi.TextRendererKeep(func(a0 unsafe.Pointer) uintptr { return textRendererKeep((*textRenderer)(a0)) }),
		ffi.TextRendererPixelSnappingDisabled(func(a0 unsafe.Pointer, a1 uintptr, a2 *int32) uintptr {
			return textRendererPixelSnappingDisabled((*textRenderer)(a0), a1, a2)
		}),
		ffi.TextRendererCurrentTransform(func(a0 unsafe.Pointer, a1 uintptr, a2 unsafe.Pointer) uintptr {
			return textRendererCurrentTransform((*textRenderer)(a0), a1, (*matrix3x2)(a2))
		}),
		ffi.TextRendererPixelsPerDip(func(a0 unsafe.Pointer, a1 unsafe.Pointer, a2 *float32) uintptr {
			return textRendererPixelsPerDip((*textRenderer)(a0), (*textDrawContext)(a1), a2)
		}),
		ffi.TextRendererDrawGlyphRun(func(r, ctx unsafe.Pointer, x, y float32, mode uint32, run, desc, effect unsafe.Pointer) uintptr {
			return textDrawGlyphRun((*textRenderer)(r), (*textDrawContext)(ctx), x, y, mode, run, desc, (*comObject)(effect))
		}),
		// DrawUnderline and DrawStrikethrough: decorations are drawn by painter.
		textRendererDrawLine,
		textRendererDrawLine,
		// DrawInlineObject: inline attachment views are drawn as child views.
		ffi.TextRendererDrawInlineObject(func(unsafe.Pointer, uintptr, float32, float32, uintptr, int32, int32, uintptr) uintptr { return sOK }),
	}
}

// textRendererDrawLine is DrawUnderline and DrawStrikethrough.
var textRendererDrawLine = ffi.TextRendererDrawLine(func(unsafe.Pointer, uintptr, float32, float32, uintptr, uintptr) uintptr { return sOK })

func textRendererQueryInterface(r *textRenderer, iid *guid, out *unsafe.Pointer) uintptr {
	if *iid == iidUnknown || *iid == iidDWritePixelSnap || *iid == iidDWriteTextRenderer {
		*out = unsafe.Pointer(r)
		return sOK
	}
	*out = nil
	return eNoInterface
}

func textRendererKeep(*textRenderer) uintptr { return 1 }

func textRendererPixelSnappingDisabled(r *textRenderer, ctx uintptr, disabled *int32) uintptr {
	*disabled = 0
	return sOK
}

func textRendererCurrentTransform(r *textRenderer, ctx uintptr, transform *matrix3x2) uintptr {
	*transform = matrix3x2{m11: 1, m22: 1}
	return sOK
}

func textRendererPixelsPerDip(r *textRenderer, ctx *textDrawContext, pixelsPerDip *float32) uintptr {
	*pixelsPerDip = ctx.scale
	return sOK
}

// DrawUnderline and DrawStrikethrough: decorations are drawn by painter.
// textDrawGlyphRun is IDWriteTextRenderer::DrawGlyphRun.
func textDrawGlyphRun(r *textRenderer, ctx *textDrawContext, x, y float32, measuringMode uint32, glyphRun, desc unsafe.Pointer, effect *comObject) uintptr {
	if shouldSkipGlyphRun(effect.ptr()) {
		return sOK
	}
	y -= ctx.shifts[effect]
	brush := ctx.defaultBrush
	if !ctx.shadow && effect != nil {
		brush = effect
	}
	if brush == nil {
		return sOK
	}
	if ctx.colorFont && !ctx.shadow && drawColorGlyphRun(ctx.dc, x, y, measuringMode, glyphRun, desc, brush, ctx.layerBrush) {
		return sOK
	}
	ffi.RTDrawGlyphRun(ctx.dc.ptr(), ffi.Point2F{X: x, Y: y}, glyphRun, brush.ptr(), uintptr(measuringMode))
	return sOK
}

// shouldSkipGlyphRun reports whether a glyph run's drawing effect marks a hidden span.
func shouldSkipGlyphRun(effectPtr uintptr) bool {
	return effectPtr == hiddenEffectObj.ptr()
}

// drawColorGlyphRun translates a color font run (such as COLR emoji) into colored layers and draws each one; it returns false for monochrome runs.
func drawColorGlyphRun(dc *comObject, x, y float32, measuringMode uint32, glyphRun, desc unsafe.Pointer, defaultBrush, sharedLayerBrush *comObject) bool {
	f2 := theDWriteFactory2()
	if f2 == nil {
		return false
	}
	var enum *comObject
	hr := ffi.DW2TranslateColorGlyphRun(f2.ptr(), x, y, glyphRun, desc, uintptr(measuringMode), 0, 0, unsafe.Pointer(&enum))
	if failed(hr) || enum == nil {
		return false
	}
	defer enum.release()
	var ownedBrush *comObject
	defer releaseAll(&ownedBrush)
	layerBrush := sharedLayerBrush
	for {
		var hasRun int32
		if failed(ffi.ColorEnumMoveNext(enum.ptr(), &hasRun)) || hasRun == 0 {
			break
		}
		var run *colorGlyphRun
		if failed(ffi.ColorEnumGetCurrentRun(enum.ptr(), unsafe.Pointer(&run))) || run == nil {
			break
		}
		brush := defaultBrush
		if run.paletteIndex != 0xffff {
			if layerBrush == nil {
				ffi.RTCreateSolidColorBrush(dc.ptr(), unsafe.Pointer(&run.runColor), 0, unsafe.Pointer(&ownedBrush))
				layerBrush = ownedBrush
			} else {
				ffi.BrushSetColor(layerBrush.ptr(), unsafe.Pointer(&run.runColor))
			}
			if layerBrush != nil {
				brush = layerBrush
			}
		}
		ffi.RTDrawGlyphRun(dc.ptr(), ffi.Point2F{X: run.baselineOriginX, Y: run.baselineOriginY}, unsafe.Pointer(&run.glyphRun), brush.ptr(), uintptr(measuringMode))
	}
	return true
}
