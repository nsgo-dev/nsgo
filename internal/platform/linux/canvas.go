//go:build linux && !android

package linux

import (
	"context"
	"image"
	"math"
	"runtime"
	"slices"
	"sync"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// cairoMatrix is cairo_matrix_t: it maps (x, y) to (xx*x + xy*y + x0,
// yx*x + yy*y + y0), the order of a canvas's a, b, c, d, e, f.
type cairoMatrix struct{ xx, yx, xy, yy, x0, y0 float64 }

func (m cairoMatrix) then(n cairoMatrix) cairoMatrix {
	return cairoMatrix{
		xx: m.xx*n.xx + m.xy*n.yx, yx: m.yx*n.xx + m.yy*n.yx,
		xy: m.xx*n.xy + m.xy*n.yy, yy: m.yx*n.xy + m.yy*n.yy,
		x0: m.xx*n.x0 + m.xy*n.y0 + m.x0, y0: m.yx*n.x0 + m.yy*n.y0 + m.y0,
	}
}

func (m cairoMatrix) invert() (cairoMatrix, bool) {
	det := m.xx*m.yy - m.yx*m.xy
	if det == 0 || math.IsNaN(det) {
		return cairoMatrix{}, false
	}
	return cairoMatrix{xx: m.yy / det, yx: -m.yx / det, xy: -m.xy / det, yy: m.xx / det,
		x0: (m.xy*m.y0 - m.yy*m.x0) / det, y0: (m.yx*m.x0 - m.xx*m.y0) / det}, true
}

// hbColor holds the HarfBuzz OpenType color-glyph inspection functions, bound
// lazily so apps that never fill canvas text as a path pay nothing for them.
var hbColor struct {
	once sync.Once
}

func bindHarfBuzzColor() {
	hbColor.once.Do(func() {
		lib, err := loadSharedLib("HarfBuzz", "libharfbuzz.so.0", "libharfbuzz.so")
		if err != nil {
			return
		}
		bindOptional(&ffi.Sym.HbFontGetFace, lib, "hb_font_get_face")
		bindOptional(&ffi.Sym.HbOtColorHasPng, lib, "hb_ot_color_has_png")
		bindOptional(&ffi.Sym.HbOtColorHasLayers, lib, "hb_ot_color_has_layers")
		bindOptional(&ffi.Sym.HbOtColorHasPaint, lib, "hb_ot_color_has_paint")
		bindOptional(&ffi.Sym.HbOtColorHasSvg, lib, "hb_ot_color_has_svg")
		bindOptional(&ffi.Sym.HbOtColorGlyphGetLayers, lib, "hb_ot_color_glyph_get_layers")
		bindOptional(&ffi.Sym.HbOtColorGlyphHasPaint, lib, "hb_ot_color_glyph_has_paint")
		bindOptional(&ffi.Sym.HbOtColorGlyphReferenceSvg, lib, "hb_ot_color_glyph_reference_svg")
		bindOptional(&ffi.Sym.HbBlobGetLength, lib, "hb_blob_get_length")
		bindOptional(&ffi.Sym.HbBlobDestroy, lib, "hb_blob_destroy")
	})
}

// What TextRenderingGeometricPrecision sets on a text's Pango context.

// geometricFontOptions are Cairo's font options for glyphs placed exactly:
// no hinting of their outlines or metrics. They live as long as the
// process.
var (
	geometricFontOptionsOnce sync.Once
	geometricFontOptionsVal  uintptr
)

func geometricFontOptions() uintptr {
	geometricFontOptionsOnce.Do(func() {
		geometricFontOptionsVal = func() uintptr {
			// CAIRO_HINT_STYLE_NONE = 1, CAIRO_HINT_METRICS_OFF = 1.
			const hintStyleNone, hintMetricsOff = 1, 1
			o := ffi.CairoFontOptionsCreate()
			ffi.CairoFontOptionsSetHintStyle(o, hintStyleNone)
			ffi.CairoFontOptionsSetHintMetrics(o, hintMetricsOff)
			return o
		}()
	})
	return geometricFontOptionsVal
}

func bindCanvas(cairoLib, pangocairoLib uintptr) {
	reg := bindSym
	reg(&ffi.Sym.CairoSetDash, cairoLib, "cairo_set_dash")
	reg(&ffi.Sym.CairoSetMiterLimit, cairoLib, "cairo_set_miter_limit")
	reg(&ffi.Sym.CairoTransform, cairoLib, "cairo_transform")
	reg(&ffi.Sym.CairoSetMatrix, cairoLib, "cairo_set_matrix")
	reg(&ffi.Sym.CairoGetMatrix, cairoLib, "cairo_get_matrix")
	reg(&ffi.Sym.CairoCopyPath, cairoLib, "cairo_copy_path")
	reg(&ffi.Sym.CairoAppendPath, cairoLib, "cairo_append_path")
	reg(&ffi.Sym.CairoPathDestroy, cairoLib, "cairo_path_destroy")
	reg(&ffi.Sym.CairoStrokePreserve, cairoLib, "cairo_stroke_preserve")
	reg(&ffi.Sym.CairoSetSource, cairoLib, "cairo_set_source")
	reg(&ffi.Sym.CairoPatternCreateForSurface, cairoLib, "cairo_pattern_create_for_surface")
	reg(&ffi.Sym.CairoPatternCreateLinear, cairoLib, "cairo_pattern_create_linear")
	reg(&ffi.Sym.CairoPatternCreateRadial, cairoLib, "cairo_pattern_create_radial")
	reg(&ffi.Sym.CairoPatternCreateMesh, cairoLib, "cairo_pattern_create_mesh")
	reg(&ffi.Sym.CairoMeshPatternBeginPatch, cairoLib, "cairo_mesh_pattern_begin_patch")
	reg(&ffi.Sym.CairoMeshPatternEndPatch, cairoLib, "cairo_mesh_pattern_end_patch")
	reg(&ffi.Sym.CairoMeshPatternMoveTo, cairoLib, "cairo_mesh_pattern_move_to")
	reg(&ffi.Sym.CairoMeshPatternLineTo, cairoLib, "cairo_mesh_pattern_line_to")
	reg(&ffi.Sym.CairoMeshPatternCurveTo, cairoLib, "cairo_mesh_pattern_curve_to")
	reg(&ffi.Sym.CairoMeshPatternSetCornerColorRgba, cairoLib, "cairo_mesh_pattern_set_corner_color_rgba")
	reg(&ffi.Sym.CairoPatternAddColorStopRgba, cairoLib, "cairo_pattern_add_color_stop_rgba")
	reg(&ffi.Sym.CairoPatternSetExtend, cairoLib, "cairo_pattern_set_extend")
	reg(&ffi.Sym.CairoPatternSetMatrix, cairoLib, "cairo_pattern_set_matrix")
	reg(&ffi.Sym.CairoPatternDestroy, cairoLib, "cairo_pattern_destroy")
	reg(&ffi.Sym.CairoMaskSurface, cairoLib, "cairo_mask_surface")
	reg(&ffi.Sym.CairoMask, cairoLib, "cairo_mask")
	reg(&ffi.Sym.CairoPopGroup, cairoLib, "cairo_pop_group")
	reg(&ffi.Sym.CairoImageSurfaceCreateForData, cairoLib, "cairo_image_surface_create_for_data")
	reg(&ffi.Sym.PangoCairoLayoutPath, pangocairoLib, "pango_cairo_layout_path")
	reg(&ffi.Sym.PangoCairoGlyphStringPath, pangocairoLib, "pango_cairo_glyph_string_path")
	bindOptional(&ffi.Sym.PangoFontGetHbFont, pangoLib, "pango_font_get_hb_font")
	bindSym(&ffi.Sym.PangoContextGetFontMap, pangoLib, "pango_context_get_font_map")
	bindSym(&ffi.Sym.PangoContextGetBaseDir, pangoLib, "pango_context_get_base_dir")
	bindSym(&ffi.Sym.PangoCairoContextSetFontOptions, pangocairoLib, "pango_cairo_context_set_font_options")
	bindSym(&ffi.Sym.CairoFontOptionsCreate, cairoLib, "cairo_font_options_create")
	bindSym(&ffi.Sym.CairoFontOptionsSetHintMetrics, cairoLib, "cairo_font_options_set_hint_metrics")
	bindSym(&ffi.Sym.CairoFontOptionsSetHintStyle, cairoLib, "cairo_font_options_set_hint_style")
	bindRasterCairo(cairoLib)
}

// Cairo's operators of each CompositeOp.
var cairoOperators = [...]int32{
	driver.CompositeSourceOver: 2, driver.CompositeSourceIn: 3, driver.CompositeSourceOut: 4,
	driver.CompositeSourceAtop: 5, driver.CompositeDestinationOver: 7, driver.CompositeDestinationIn: 8,
	driver.CompositeDestinationOut: 9, driver.CompositeDestinationAtop: 10, driver.CompositeLighter: 12,
	driver.CompositeCopy: 1, driver.CompositeXor: 11, driver.CompositeMultiply: 14, driver.CompositeScreen: 15,
	driver.CompositeOverlay: 16, driver.CompositeDarken: 17, driver.CompositeLighten: 18,
	driver.CompositeColorDodge: 19, driver.CompositeColorBurn: 20, driver.CompositeHardLight: 21,
	driver.CompositeSoftLight: 22, driver.CompositeDifference: 23, driver.CompositeExclusion: 24,
	driver.CompositeHue: 25, driver.CompositeSaturation: 26, driver.CompositeColor: 27,
	driver.CompositeLuminosity: 28,
}

// canvasState is what Save and Restore keep while a Drawing plays,
// besides Cairo's own state.
type canvasState struct {
	fill, stroke         driver.Color
	fillGrad, strokeGrad *driver.CanvasGradient
	width, miter         float64
	cap, join            int32
	dash                 []float64
	dashOffset           float64
	alpha                float64
	shadow               driver.DrawOp // DrawShadow, or zero for none
}

// canvasPlayer replays a drawing into a Cairo context, as the web's 2D
// context does.
type canvasPlayer struct {
	w                *window
	v                *view
	drawing          *driver.Drawing
	cr               uintptr
	base             cairoMatrix // the canvas's own coordinates
	size             rect
	scale            float64
	textContext      uintptr
	resolveImage     func(driver.ImageSource) *imageSlot
	resolveOffscreen func(*driver.OffscreenCanvas) *offscreenEntry
	st               canvasState
	stack            []canvasState
	waited           bool
}

// changedNatives hands components the animated props that changed.
func (w *window) changedNatives() {
	w.animator.ChangedNatives(func(id driver.NodeID, b driver.NativeBinding, num float64, col driver.Color) {
		if v := w.view(id); v != nil && v.native != nil {
			driver.SetAnimatedProp(v.native.comp, b, num, col)
		}
	})
}

// playCanvas replays v's drawing into cr at r, as the web's 2D context
// does.
func (w *window) playCanvas(v *view, cr uintptr, r rect) {
	w.playCanvasFrom(v, cr, r, w.animator.CanvasOps(v.id, v.drawing), driver.CanvasSplit{}, nil)
}

// playCanvasFrom replays ops into cr at r, leaving out what split skips
// (raster.go) and calling before, when set, with each op's index first.
func (w *window) playCanvasFrom(v *view, cr uintptr, r rect, ops []driver.DrawOp, split driver.CanvasSplit,
	before func(at int)) bool {
	return w.playCanvasOps(v, v.drawing, cr, r, ops, split, before)
}

func (w *window) playCanvasOps(v *view, d *driver.Drawing, cr uintptr, r rect, ops []driver.DrawOp, split driver.CanvasSplit,
	before func(at int)) bool {
	ffi.CairoSave(cr)
	ffi.CairoRectangle(cr, r.x, r.y, r.w, r.h)
	ffi.CairoClip(cr)
	ffi.CairoTranslate(cr, r.x, r.y)
	p := &canvasPlayer{w: w, v: v, drawing: d, cr: cr, size: r,
		st: canvasState{fill: driver.RGB(0x000000), stroke: driver.RGB(0x000000), width: 1, miter: 10, alpha: 1}}
	cairoGetMatrix(cr, &p.base)
	ffi.CairoNewPath(cr)
	for i := range ops {
		if before != nil {
			before(i)
		}
		if split.Skips(i, &ops[i]) {
			continue
		}
		p.play(&ops[i])
	}
	for range p.stack {
		ffi.CairoRestore(cr)
	}
	ffi.CairoRestore(cr)
	return p.waited
}

func (p *canvasPlayer) play(op *driver.DrawOp) {
	cr := p.cr
	f := func(v float32) float64 { return float64(v) }
	switch op.Kind {
	case driver.DrawSave:
		ffi.CairoSave(cr)
		p.stack = append(p.stack, p.st)
	case driver.DrawRestore:
		if n := len(p.stack); n > 0 {
			p.st = p.stack[n-1]
			p.stack = p.stack[:n-1]
			ffi.CairoRestore(cr)
		}
	case driver.DrawTranslate:
		ffi.CairoTranslate(cr, f(op.X), f(op.Y))
	case driver.DrawScale:
		if op.X != 0 && op.Y != 0 {
			ffi.CairoScale(cr, f(op.X), f(op.Y))
		}
	case driver.DrawRotate:
		ffi.CairoRotate(cr, f(op.A))
	case driver.DrawTransform:
		m := cairoMatrix{f(op.X1), f(op.Y1), f(op.X2), f(op.Y2), f(op.X), f(op.Y)}
		if _, ok := m.invert(); ok {
			cairoTransform(cr, &m)
		}
	case driver.DrawSetTransform:
		m := cairoMatrix{f(op.X1), f(op.Y1), f(op.X2), f(op.Y2), f(op.X), f(op.Y)}
		if _, ok := m.invert(); ok {
			m = p.base.then(m)
			cairoSetMatrix(cr, &m)
		}
	case driver.DrawBeginPath:
		ffi.CairoNewPath(cr)
	case driver.DrawMoveTo:
		ffi.CairoMoveTo(cr, f(op.X), f(op.Y))
	case driver.DrawLineTo:
		ffi.CairoLineTo(cr, f(op.X), f(op.Y))
	case driver.DrawQuadTo:
		var x0, y0 float64
		ffi.CairoGetCurrentPoint(cr, &x0, &y0)
		ffi.CairoCurveTo(cr, x0+2*(f(op.X1)-x0)/3, y0+2*(f(op.Y1)-y0)/3,
			f(op.X)+2*(f(op.X1)-f(op.X))/3, f(op.Y)+2*(f(op.Y1)-f(op.Y))/3, f(op.X), f(op.Y))
	case driver.DrawCubicTo:
		ffi.CairoCurveTo(cr, f(op.X1), f(op.Y1), f(op.X2), f(op.Y2), f(op.X), f(op.Y))
	case driver.DrawArc:
		r := max(f(op.R), 0)
		a0, a1 := f(op.A0), f(op.A1)
		// Cairo turns an arc past a full circle around again; the canvas
		// stops at one.
		if !op.CCW && a1-a0 > 2*math.Pi {
			a1 = a0 + 2*math.Pi
		} else if op.CCW && a0-a1 > 2*math.Pi {
			a1 = a0 - 2*math.Pi
		}
		if op.CCW {
			ffi.CairoArcNegative(cr, f(op.X), f(op.Y), r, a0, a1)
		} else {
			ffi.CairoArc(cr, f(op.X), f(op.Y), r, a0, a1)
		}
	case driver.DrawRect:
		ffi.CairoRectangle(cr, f(op.X), f(op.Y), f(op.W), f(op.H))
		ffi.CairoMoveTo(cr, f(op.X), f(op.Y))
	case driver.DrawRoundRect:
		roundRect(cr, rect{x: f(op.X), y: f(op.Y), w: f(op.W), h: f(op.H), r: f(op.R)})
	case driver.DrawEllipse:
		if op.R > 0 && op.RY > 0 {
			ffi.CairoNewSubPath(cr)
			ffi.CairoSave(cr)
			ffi.CairoTranslate(cr, f(op.X), f(op.Y))
			ffi.CairoScale(cr, f(op.R), f(op.RY))
			ffi.CairoArc(cr, 0, 0, 1, 0, 2*math.Pi)
			ffi.CairoRestore(cr)
			ffi.CairoClosePath(cr)
		}
	case driver.DrawClosePath:
		ffi.CairoClosePath(cr)
	case driver.DrawFill:
		p.shadowed(func(cr uintptr) {
			ffi.CairoSetFillRule(cr, fillRule(op.EvenOdd))
			p.source(cr, p.st.fill, p.st.fillGrad)
			ffi.CairoFillPreserve(cr)
			ffi.CairoSetFillRule(cr, 0)
		})
	case driver.DrawStroke:
		p.shadowed(func(cr uintptr) {
			p.lineStyle(cr)
			p.source(cr, p.st.stroke, p.st.strokeGrad)
			ffi.CairoStrokePreserve(cr)
		})
	case driver.DrawClip:
		path := ffi.CairoCopyPath(cr)
		ffi.CairoSetFillRule(cr, fillRule(op.EvenOdd))
		ffi.CairoClip(cr)
		ffi.CairoSetFillRule(cr, 0)
		ffi.CairoAppendPath(cr, path)
		ffi.CairoPathDestroy(path)
	case driver.DrawFillColor:
		p.st.fill, p.st.fillGrad = op.Color, nil
	case driver.DrawStrokeColor:
		p.st.stroke, p.st.strokeGrad = op.Color, nil
	case driver.DrawFillGradient:
		if op.Gradient != nil && len(op.Gradient.Stops) > 0 {
			p.st.fillGrad = op.Gradient
		}
	case driver.DrawStrokeGradient:
		if op.Gradient != nil && len(op.Gradient.Stops) > 0 {
			p.st.strokeGrad = op.Gradient
		}
	case driver.DrawLineWidth:
		p.st.width = f(op.W)
	case driver.DrawLineCap:
		p.st.cap = int32(op.Cap)
	case driver.DrawLineJoin:
		p.st.join = int32(op.Join)
	case driver.DrawMiterLimit:
		p.st.miter = f(op.W)
	case driver.DrawLineDash:
		p.st.dash = nil
		if op.Dash != nil {
			for _, l := range *op.Dash {
				p.st.dash = append(p.st.dash, float64(l))
			}
		}
	case driver.DrawLineDashOffset:
		p.st.dashOffset = f(op.W)
	case driver.DrawAlpha:
		p.st.alpha = min(max(f(op.A), 0), 1)
	case driver.DrawComposite:
		if int(op.Composite) < len(cairoOperators) {
			ffi.CairoSetOperator(cr, cairoOperators[op.Composite])
		}
	case driver.DrawShadow:
		p.st.shadow = *op
	case driver.DrawFillText, driver.DrawStrokeText:
		p.text(op)
	case driver.DrawImage:
		if !p.shaded(op) {
			if draw, ok := linuxCanvasImageOp.Get(); ok {
				draw(p, op)
			}
		}
	case driver.DrawVertices:
		if !p.shaded(op) {
			if draw, ok := linuxCanvasVerticesOp.Get(); ok {
				draw(p, op)
			}
		}
	case driver.DrawAtlas:
		if !p.shaded(op) {
			if draw, ok := linuxCanvasAtlasOp.Get(); ok {
				draw(p, op)
			}
		}
	case driver.DrawShader:
		p.shaded(op)
	case driver.DrawClear:
		path := ffi.CairoCopyPath(cr)
		ffi.CairoSave(cr)
		ffi.CairoSetOperator(cr, operatorClear)
		ffi.CairoNewPath(cr)
		ffi.CairoRectangle(cr, f(op.X), f(op.Y), f(op.W), f(op.H))
		ffi.CairoFill(cr)
		ffi.CairoRestore(cr)
		ffi.CairoAppendPath(cr, path)
		ffi.CairoPathDestroy(path)
	}
}

func fillRule(evenOdd bool) int32 {
	if evenOdd {
		return 1
	}
	return 0
}

// lineStyle gives cr the stroke settings.
func (p *canvasPlayer) lineStyle(cr uintptr) {
	ffi.CairoSetLineWidth(cr, p.st.width)
	ffi.CairoSetLineCap(cr, p.st.cap)
	ffi.CairoSetLineJoin(cr, p.st.join)
	ffi.CairoSetMiterLimit(cr, p.st.miter)
	if len(p.st.dash) == 0 {
		ffi.CairoSetDash(cr, nil, 0, 0)
	} else {
		ffi.CairoSetDash(cr, &p.st.dash[0], int32(len(p.st.dash)), p.st.dashOffset)
	}
}

// source sets c, or g when not nil, as cr's source under the global
// alpha.
func (p *canvasPlayer) source(cr uintptr, c driver.Color, g *driver.CanvasGradient) {
	p.sourceWithAlpha(cr, c, g, p.st.alpha)
}

// sourceWithAlpha sets c, or g when not nil, as cr's source under alpha.
func (p *canvasPlayer) sourceWithAlpha(cr uintptr, c driver.Color, g *driver.CanvasGradient, alpha float64) {
	if g == nil {
		setColorAlpha(cr, c, alpha)
		return
	}
	pat := gradientPattern(g, alpha, math.Hypot(p.size.w, p.size.h))
	ffi.CairoSetSource(cr, pat)
	ffi.CairoPatternDestroy(pat)
}

// gradientPattern returns a Cairo pattern of g with alpha multiplied in,
// cover long enough to reach across the canvas for a conic one.
func gradientPattern(g *driver.CanvasGradient, alpha, cover float64) uintptr {
	f := func(v float32) float64 { return float64(v) }
	var pat uintptr
	switch {
	case g.Conic:
		pat = conicPattern(g, alpha, cover+math.Hypot(f(g.X1), f(g.Y1)))
	case g.Radial:
		pat = ffi.CairoPatternCreateRadial(f(g.X1), f(g.Y1), max(f(g.R1), 0), f(g.X2), f(g.Y2), max(f(g.R2), 0))
	default:
		pat = ffi.CairoPatternCreateLinear(f(g.X1), f(g.Y1), f(g.X2), f(g.Y2))
	}
	if !g.Conic {
		for _, s := range g.Stops {
			r, gg, b, a := s.Color.Components()
			ffi.CairoPatternAddColorStopRgba(pat, min(max(float64(s.Offset), 0), 1), r, gg, b, a*alpha)
		}
		extend := int32(3) // pad
		switch g.Spread {
		case driver.SpreadRepeat:
			extend = 1
		case driver.SpreadReflect:
			extend = 2
		}
		ffi.CairoPatternSetExtend(pat, extend)
	}
	if m := g.Matrix(); m != [6]float32{1, 0, 0, 1, 0, 0} {
		// Cairo's pattern matrix maps user space into the pattern's.
		cm := cairoMatrix{f(m[0]), f(m[1]), f(m[2]), f(m[3]), f(m[4]), f(m[5])}
		if inv, ok := cm.invert(); ok {
			cairoPatternSetMatrix(pat, &inv)
		}
	}
	return pat
}

// conicPattern draws a conic gradient as a mesh of wedges reaching r
// from its center, split at its stops and every 1/64 of a turn.
func conicPattern(g *driver.CanvasGradient, alpha, r float64) uintptr {
	pat := ffi.CairoPatternCreateMesh()
	cx, cy := float64(g.X1), float64(g.Y1)
	var cuts []float64
	for i := range 64 {
		cuts = append(cuts, float64(i)/64)
	}
	for _, s := range g.Stops {
		cuts = append(cuts, min(max(float64(s.Offset), 0), 1))
	}
	cuts = append(cuts, 1)
	sortFloats(cuts)
	for i := 0; i+1 < len(cuts); i++ {
		t0, t1 := cuts[i], cuts[i+1]
		if t1-t0 < 1e-6 {
			continue
		}
		a0 := float64(g.Angle) + 2*math.Pi*t0
		a1 := float64(g.Angle) + 2*math.Pi*t1
		k := 4.0 / 3 * math.Tan((a1-a0)/4)
		x0, y0 := cx+r*math.Cos(a0), cy+r*math.Sin(a0)
		x1, y1 := cx+r*math.Cos(a1), cy+r*math.Sin(a1)
		c0, c1 := g.At(t0), g.At(t1)
		ffi.CairoMeshPatternBeginPatch(pat)
		ffi.CairoMeshPatternMoveTo(pat, cx, cy)
		ffi.CairoMeshPatternLineTo(pat, x0, y0)
		ffi.CairoMeshPatternCurveTo(pat, x0-k*r*math.Sin(a0), y0+k*r*math.Cos(a0), x1+k*r*math.Sin(a1), y1-k*r*math.Cos(a1), x1, y1)
		ffi.CairoMeshPatternLineTo(pat, cx, cy)
		for corner, c := range []driver.Color{c0, c0, c1, c1} {
			r, gg, b, a := c.Components()
			ffi.CairoMeshPatternSetCornerColorRgba(pat, uint32(corner), r, gg, b, a*alpha)
		}
		ffi.CairoMeshPatternEndPatch(pat)
	}
	return pat
}

func sortFloats(v []float64) {
	for i := 1; i < len(v); i++ {
		for j := i; j > 0 && v[j] < v[j-1]; j-- {
			v[j], v[j-1] = v[j-1], v[j]
		}
	}
}

// shadowed draws with draw, which paints on the context it is given
// from its current path, first into a mask for the shadow when one is
// on, which it blurs and paints offset in the shadow's color.
func (p *canvasPlayer) shadowed(draw func(cr uintptr)) {
	sh := p.st.shadow
	if sh.Color&0xff == 0 || (sh.X == 0 && sh.Y == 0 && sh.R == 0) {
		draw(p.cr)
		return
	}
	scale := p.scale
	if scale <= 0 {
		scale = 1
		if p.w != nil {
			scale = math.Max(float64(p.w.env.PixelRatio), 1)
		}
		if p.v != nil && p.v.canvas.raster != nil && p.v.canvas.raster.scale > 0 {
			scale = p.v.canvas.raster.scale
		}
	}
	blur := float64(sh.R) / 2 * scale // the Gaussian's deviation
	pad := math.Ceil(3 * blur)
	w, h := int(math.Ceil(p.size.w*scale+2*pad)), int(math.Ceil(p.size.h*scale+2*pad))
	if w <= 0 || h <= 0 || w*h > 1<<24 {
		draw(p.cr)
		return
	}
	const formatA8 = 2
	stride := (w + 3) &^ 3
	buf := make([]byte, stride*h)
	surf := ffi.CairoImageSurfaceCreateForData(unsafe.Pointer(&buf[0]), formatA8, int32(w), int32(h), int32(stride))
	mask := ffi.CairoCreate(surf)
	// The mask's space: the canvas's points, scaled, inside the padding,
	// then the transform the drawing has now.
	var m cairoMatrix
	cairoGetMatrix(p.cr, &m)
	if inv, ok := p.base.invert(); ok {
		m = cairoMatrix{xx: scale, yy: scale, x0: pad, y0: pad}.then(inv.then(m))
	}
	cairoSetMatrix(mask, &m)
	path := ffi.CairoCopyPath(p.cr)
	ffi.CairoAppendPath(mask, path)
	ffi.CairoPathDestroy(path)
	draw(mask)
	ffi.CairoDestroy(mask)
	ffi.CairoSurfaceFlush(surf)
	boxBlur(buf, w, h, stride, blur)
	ffi.CairoSurfaceMarkDirty(surf)
	ffi.CairoSave(p.cr)
	inv := cairoMatrix{xx: 1 / scale, yy: 1 / scale, x0: (float64(sh.X)*scale - pad) / scale,
		y0: (float64(sh.Y)*scale - pad) / scale}
	full := p.base.then(inv)
	cairoSetMatrix(p.cr, &full)
	setColorAlpha(p.cr, sh.Color, 1)
	ffi.CairoMaskSurface(p.cr, surf, 0, 0)
	ffi.CairoRestore(p.cr)
	ffi.CairoSurfaceDestroy(surf)
	runtime.KeepAlive(buf)
	draw(p.cr)
}

// boxBlur blurs an alpha mask with three box blurs each way, close to a
// Gaussian of deviation sigma.
func boxBlur(buf []byte, w, h, stride int, sigma float64) {
	if sigma < 0.5 {
		return
	}
	// Three boxes of width sqrt(12σ²/3 + 1) make a Gaussian of σ.
	r := max(int(math.Round((math.Sqrt(4*sigma*sigma+1)-1)/2)), 1)
	line := make([]int, max(w, h))
	pass := func(get func(i int) byte, set func(i int, v byte), n int) {
		for i := range n {
			line[i] = int(get(i))
		}
		sum := 0
		for i := -r; i <= r; i++ {
			sum += line[min(max(i, 0), n-1)]
		}
		for i := range n {
			set(i, byte(sum/(2*r+1)))
			sum += line[min(i+r+1, n-1)] - line[max(i-r, 0)]
		}
	}
	for range 3 {
		for y := range h {
			row := buf[y*stride:]
			pass(func(i int) byte { return row[i] }, func(i int, v byte) { row[i] = v }, w)
		}
		for x := range w {
			pass(func(i int) byte { return buf[i*stride+x] }, func(i int, v byte) { buf[i*stride+x] = v }, h)
		}
	}
}

// text draws one line of text at the op's point, moved by its alignment,
// leaving the current path as it was.
func (p *canvasPlayer) text(op *driver.DrawOp) {
	if op.Text == "" {
		return
	}
	cr := p.cr
	precise := op.TextRendering == driver.TextRenderingGeometricPrecision
	l := p.textLayout(op.Text, op.Font, precise)
	defer gObjectUnref(l)
	baseline := float64(ffi.PangoLayoutGetBaseline(l)) / pangoScale
	x, y := float64(op.X+op.X1), float64(op.Y+op.Y1)-baseline
	saved := ffi.CairoCopyPath(cr)
	defer func() {
		ffi.CairoNewPath(cr)
		ffi.CairoAppendPath(cr, saved)
		ffi.CairoPathDestroy(saved)
	}()
	ffi.CairoNewPath(cr)
	stroke := op.Kind == driver.DrawStrokeText
	// Cairo shows glyphs at whole pixels down, where their outlines
	// fill exactly.
	if !stroke && !precise && p.st.fillGrad == nil && p.st.shadow.Color&0xff == 0 {
		ffi.CairoMoveTo(cr, x, y)
		setColorAlpha(cr, p.st.fill, p.st.alpha)
		ffi.PangoCairoShowLayout(cr, l)
		return
	}
	if !stroke {
		var runBuf [8]textRun
		if runs, hasColor := layoutTextRuns(l, x, y, runBuf[:0]); hasColor {
			p.fillMixedTextRuns(l, runs)
			return
		}
	}
	ffi.CairoMoveTo(cr, x, y)
	ffi.PangoCairoLayoutPath(cr, l)
	p.shadowed(func(cr uintptr) {
		if stroke {
			p.lineStyle(cr)
			p.source(cr, p.st.stroke, p.st.strokeGrad)
			ffi.CairoStrokePreserve(cr)
			return
		}
		p.source(cr, p.st.fill, p.st.fillGrad)
		ffi.CairoFillPreserve(cr)
	})
}

// textRun holds one PangoGlyphItem from a canvas text layout and its baseline
// origin in user space.
type textRun struct {
	run    uintptr
	font   uintptr
	glyphs uintptr
	x, y   float64
	color  bool
}

// layoutTextRuns walks l's runs, computing each run's baseline origin from the
// layout's top-left (x, y) and whether the run carries OpenType color glyphs.
func layoutTextRuns(l uintptr, x, y float64, out []textRun) ([]textRun, bool) {
	iter := ffi.PangoLayoutGetIter(l)
	defer ffi.PangoLayoutIterFree(iter)
	hasColor := false
	for {
		if run := ffi.PangoLayoutIterGetRunReadonly(iter); run != 0 {
			gi := (*pangoGlyphItem)(cPointer(run))
			if gi.item != nil && gi.glyphs != nil && gi.item.analysis.font != 0 {
				var logical pangoRectangle
				pangoLayoutIterGetRunExtents(iter, nil, &logical)
				rb := ffi.PangoLayoutIterGetRunBaseline(iter)
				c := runHasColorGlyphs(gi)
				hasColor = hasColor || c
				out = append(out, textRun{
					run:    run,
					font:   gi.item.analysis.font,
					glyphs: uintptr(unsafe.Pointer(gi.glyphs)),
					x:      x + float64(logical.X)/pangoScale,
					y:      y + float64(rb)/pangoScale,
					color:  c,
				})
			}
		}
		if ffi.PangoLayoutIterNextRun(iter) == 0 {
			break
		}
	}
	return out, hasColor
}

// runHasColorGlyphs reports whether any glyph in gi has an OpenType color
// representation (COLR v0 layers, COLR v1 paint, CBDT/sbix PNG, or SVG).
// Path extraction via pango_cairo_layout_path loses those layers and bitmaps.
func runHasColorGlyphs(gi *pangoGlyphItem) bool {
	if gi == nil || gi.item == nil || gi.glyphs == nil || gi.glyphs.numGlyphs <= 0 || gi.glyphs.glyphs == nil {
		return false
	}
	font := gi.item.analysis.font
	if font == 0 || ffi.Sym.PangoFontGetHbFont == 0 {
		return false
	}
	hbFont := ffi.PangoFontGetHbFont(font)
	if hbFont == 0 {
		return false
	}
	bindHarfBuzzColor()
	if ffi.Sym.HbFontGetFace == 0 {
		return false
	}
	face := ffi.HbFontGetFace(hbFont)
	if face == 0 {
		return false
	}
	if ffi.Sym.HbOtColorHasPng != 0 && ffi.HbOtColorHasPng(face) != 0 {
		// CBDT/CBLC and sbix bitmap color fonts have no vector outlines for
		// pango_cairo_glyph_string_path, so always render their runs as glyphs.
		return true
	}
	hasLayers := ffi.Sym.HbOtColorHasLayers != 0 && ffi.HbOtColorHasLayers(face) != 0
	hasPaint := ffi.Sym.HbOtColorHasPaint != 0 && ffi.HbOtColorHasPaint(face) != 0
	hasSVG := ffi.Sym.HbOtColorHasSvg != 0 && ffi.HbOtColorHasSvg(face) != 0
	if !hasLayers && !hasPaint && !hasSVG {
		return false
	}
	glyphs := unsafe.Slice(gi.glyphs.glyphs, int(gi.glyphs.numGlyphs))
	for i := range glyphs {
		gid := glyphs[i].glyph
		// Skip Pango's empty, unknown, and invalid placeholder glyph IDs.
		if gid >= 0x0fffffff {
			continue
		}
		if hasLayers && ffi.Sym.HbOtColorGlyphGetLayers != 0 && ffi.HbOtColorGlyphGetLayers(face, gid, 0, nil, 0) > 0 {
			return true
		}
		if hasPaint && ffi.Sym.HbOtColorGlyphHasPaint != 0 && ffi.HbOtColorGlyphHasPaint(face, gid) != 0 {
			return true
		}
		if hasSVG && ffi.Sym.HbOtColorGlyphReferenceSvg != 0 && ffi.Sym.HbBlobGetLength != 0 && ffi.Sym.HbBlobDestroy != 0 {
			if blob := ffi.HbOtColorGlyphReferenceSvg(face, gid); blob != 0 {
				n := ffi.HbBlobGetLength(blob)
				ffi.HbBlobDestroy(blob)
				if n > 0 {
					return true
				}
			}
		}
	}
	return false
}

// fillMixedTextRuns fills monochrome runs as outlines (keeping geometric
// precision and canvas-space gradients) while rendering color-glyph runs via
// pango_cairo_show_glyph_item so emoji and COLR/SVG glyphs keep their colors
// and still cast shadows.
func (p *canvasPlayer) fillMixedTextRuns(l uintptr, runs []textRun) {
	cr := p.cr
	hasPath := false
	for _, r := range runs {
		if !r.color {
			ffi.CairoMoveTo(cr, r.x, r.y)
			ffi.PangoCairoGlyphStringPath(cr, r.font, r.glyphs)
			hasPath = true
		}
	}
	cText := ffi.PangoLayoutGetText(l)
	p.shadowed(func(cr uintptr) {
		if hasPath {
			p.source(cr, p.st.fill, p.st.fillGrad)
			ffi.CairoFill(cr)
		}
		for _, r := range runs {
			if !r.color {
				continue
			}
			if p.st.alpha < 1 {
				ffi.CairoPushGroup(cr)
				ffi.CairoMoveTo(cr, r.x, r.y)
				p.sourceWithAlpha(cr, p.st.fill, p.st.fillGrad, 1)
				ffi.PangoCairoShowGlyphItem(cr, cText, r.run)
				pat := ffi.CairoPopGroup(cr)
				ffi.CairoSetSource(cr, pat)
				ffi.CairoPaintWithAlpha(cr, p.st.alpha)
				ffi.CairoPatternDestroy(pat)
			} else {
				ffi.CairoMoveTo(cr, r.x, r.y)
				p.source(cr, p.st.fill, p.st.fillGrad)
				ffi.PangoCairoShowGlyphItem(cr, cText, r.run)
			}
		}
	})
}

// textLayout returns text in font as a Pango layout for p.cr, using p.textContext
// when set so windowless or off-main-thread renders never touch the default font map.
// A precise layout neither hints nor rounds its glyphs' positions, in a
// context of its own.
func (p *canvasPlayer) textLayout(text string, font driver.Font, precise bool) uintptr {
	if font.Size == 0 {
		font.Size = driver.DefaultFontSize
	}
	var l uintptr
	switch {
	case p.textContext != 0 && precise:
		ctx := ffi.PangoFontMapCreateContext(ffi.PangoContextGetFontMap(p.textContext))
		ffi.PangoContextSetBaseDir(ctx, ffi.PangoContextGetBaseDir(p.textContext))
		geometricContext(ctx)
		ffi.PangoCairoUpdateContext(p.cr, ctx)
		l = ffi.PangoLayoutNew(ctx)
		gObjectUnref(ctx) // the layout keeps it
	case p.textContext != 0:
		ffi.PangoCairoUpdateContext(p.cr, p.textContext)
		l = ffi.PangoLayoutNew(p.textContext)
	default:
		l = ffi.PangoCairoCreateLayout(p.cr) // in a context of its own
		if precise {
			geometricContext(ffi.PangoLayoutGetContext(l))
		} else {
			pangoContextSetRoundGlyphPositions(ffi.PangoLayoutGetContext(l), false)
		}
		ffi.PangoLayoutContextChanged(l)
	}
	desc := fontDescription(font, uiFontFamily())
	defer ffi.PangoFontDescriptionFree(desc)
	ffi.PangoLayoutSetFontDescription(l, desc)
	// A description has no OpenType features; an attribute carries them.
	if f := driver.FontPangoFeatures(font); f != "" {
		attrs := ffi.PangoAttrListNew()
		ffi.PangoAttrListInsert(attrs, ffi.PangoAttrFontFeaturesNew(cstr(f)))
		ffi.PangoLayoutSetAttributes(l, attrs)
		ffi.PangoAttrListUnref(attrs)
	}
	ffi.PangoLayoutSetText(l, cstr(text), int32(len(text)))
	return l
}

// geometricContext makes ctx place glyphs exactly.
func geometricContext(ctx uintptr) {
	ffi.PangoCairoContextSetFontOptions(ctx, geometricFontOptions())
	pangoContextSetRoundGlyphPositions(ctx, false)
}

// fontDescription returns a new PangoFontDescription of font, whose size is set and whose system families are the UI font ui. The caller frees it.
func fontDescription(font driver.Font, ui string) uintptr {
	desc := ffi.PangoFontDescriptionNew()
	ffi.PangoFontDescriptionSetFamily(desc, cstr(pangoFamilies(font.Family, ui)))
	ffi.PangoFontDescriptionSetAbsoluteSize(desc, float64(font.Size*pangoScale))
	if font.Weight != 0 {
		ffi.PangoFontDescriptionSetWeight(desc, int32(font.Weight))
	}
	if font.Italic {
		ffi.PangoFontDescriptionSetStyle(desc, pangoStyleItalic)
	}
	if vars := driver.FontPangoVariations(font); vars != "" {
		ffi.PangoFontDescriptionSetVariations(desc, cstr(vars))
	}
	return desc
}

// canvasImages are the images a window's canvases draw, by
// ImageSource.Key.
type canvasImages map[string]*imageSlot

// image draws op's image once it is loaded, and the canvas again when it
// loads.
func (p *canvasPlayer) image(op *driver.DrawOp) {
	imgSrc := p.drawing.Image(op)
	if imgSrc == nil {
		return
	}
	var surf uintptr
	var picWidth int
	var nat driver.Size
	if imgSrc.Offscreen != nil {
		e := p.offscreenSurface(imgSrc.Offscreen)
		if e == nil || e.surface == 0 {
			return
		}
		surf, picWidth, nat = e.tinted(op), e.width, offscreenPoints(*imgSrc, e)
		if surf == 0 {
			return
		}
	} else {
		s := p.canvasImage(*imgSrc)
		if s == nil || s.pic == nil {
			p.waited = p.waited || (s != nil && s.load != nil)
			return
		}
		surf = s.canvasSurface(op)
		if surf == 0 {
			return
		}
		picWidth, nat = s.pic.width, natural(s)
	}
	p.drawImage(op, surf, picWidth, nat)
}

// drawImage draws surf, picWidth pixels wide and nat points in size, as op
// places it.
func (p *canvasPlayer) drawImage(op *driver.DrawOp, surf uintptr, picWidth int, nat driver.Size) {
	if surf == 0 || picWidth <= 0 {
		return
	}
	f := func(v float32) float64 { return float64(v) }
	w, h := f(op.W), f(op.H)
	if w == 0 && h == 0 {
		w, h = float64(nat.Width), float64(nat.Height)
	}
	sx, sy, sw, sh := 0.0, 0.0, float64(nat.Width), float64(nat.Height)
	if op.X2 != 0 || op.Y2 != 0 {
		sx, sy, sw, sh = f(op.X1), f(op.Y1), f(op.X2), f(op.Y2)
	}
	if sw <= 0 || sh <= 0 || nat.Width <= 0 {
		return
	}
	cr := p.cr
	saved := ffi.CairoCopyPath(cr)
	ffi.CairoNewPath(cr)
	ffi.CairoRectangle(cr, f(op.X), f(op.Y), w, h)
	p.shadowed(func(cr uintptr) {
		ffi.CairoSave(cr)
		ffi.CairoClip(cr)
		ffi.CairoTranslate(cr, f(op.X), f(op.Y))
		ffi.CairoScale(cr, w/sw, h/sh)
		ffi.CairoTranslate(cr, -sx, -sy)
		// The picture's pixels in the image's points.
		k := float64(nat.Width) / float64(picWidth)
		ffi.CairoScale(cr, k, k)
		setPictureSource(cr, surf, op.Sampling)
		// Pad edge texels so bilinear scaling does not blend with transparent
		// pixels outside the source surface; the clip above bounds the draw.
		ffi.CairoPatternSetExtend(ffi.CairoGetSource(cr), 3) // CAIRO_EXTEND_PAD
		ffi.CairoPaintWithAlpha(cr, p.st.alpha)
		ffi.CairoRestore(cr)
	})
	ffi.CairoNewPath(cr)
	ffi.CairoAppendPath(cr, saved)
	ffi.CairoPathDestroy(saved)
}

func (s *imageSlot) canvasSurface(op *driver.DrawOp) uintptr {
	if !op.Tinted || op.Color == 0xffffffff {
		return s.surfaceOf(0)
	}
	if s.canvasTint != 0 && s.canvasTintColor == op.Color {
		return s.canvasTint
	}
	if s.canvasTint != 0 {
		ffi.CairoSurfaceDestroy(s.canvasTint)
	}
	s.canvasTint = s.pic.makeSurface(op.Color, true)
	s.canvasTintColor = op.Color
	return s.canvasTint
}

// canvasImage returns src's picture slot, loading it the first time and
// drawing v again when it loads.
func (w *window) canvasImage(src driver.ImageSource, v *view) *imageSlot {
	if w.canvasClosed {
		return nil
	}
	w.canvasImageUse++
	if !w.canvasPassPosted {
		// The frame under way draws every canvas before the main loop runs posted work.
		w.canvasPassPosted = true
		w.post(w.endCanvasPass)
	}
	if src.Pixels != nil {
		return w.canvasFrame(src)
	}
	key := src.Key()
	if s := w.canvasImages[key]; s != nil {
		s.used = w.canvasImageUse
		if s.pic == nil && s.load != nil {
			w.canvasWaiting[key] = appendView(w.canvasWaiting[key], v)
		}
		return s
	}
	if w.canvasImages == nil {
		w.canvasImages = canvasImages{}
		w.canvasWaiting = map[string][]*view{}
	}
	reserve := 0
	if w.canvasKept[key] == 0 {
		reserve = 1
	}
	w.evictCanvasImages(reserve)
	s := &imageSlot{src: src, used: w.canvasImageUse}
	w.canvasImages[key] = s
	w.canvasWaiting[key] = []*view{v}
	ctx, cancel := context.WithCancel(context.Background())
	ld := &imageLoad{cancel: cancel}
	s.load = ld
	go func() {
		var pic *picture
		var nbytes int64
		var err error
		if src.Compressed != nil {
			pic, err = decodeCompressedPicture(src.Compressed)
			nbytes = src.Compressed.ByteSize()
		} else if lf, isLocal, rerr := imageload.ResolveLocalFile(ctx, src); rerr != nil {
			err = rerr
		} else if isLocal {
			pic, err = decodeImageFile(ctx, lf, decodeRequest{}, nil)
			nbytes = lf.Size
		} else {
			var data []byte
			data, err = imageload.Load(ctx, src, nil)
			if err == nil {
				pic, err = decode(ctx, data)
				nbytes = int64(len(data))
			}
		}
		if ctx.Err() != nil {
			pic.free()
			return
		}
		w.post(func() {
			cancel()
			if w.canvasImages[key] != s {
				pic.free()
				return
			}
			s.load = nil
			waiting := w.canvasWaiting[key]
			delete(w.canvasWaiting, key)
			if err != nil {
				logging.Errorf("nsgo: canvas: image %s: %v", key, err)
				return
			}
			s.setPicture(pic)
			s.bytes = nbytes
			w.redrawWaiting(waiting)
			if _, unkeptBytes := w.unkeptCanvasStats(); unkeptBytes > w.canvasImageBytesLimit() {
				w.evictCanvasImages(0)
			}
		})
	}()
	return s
}

// redrawWaiting draws again the canvases and shaders that waited for an image.
func (w *window) redrawWaiting(waiting []*view) {
	for _, v := range waiting {
		switch {
		case v.deleted:
		case v.fx != nil && v.fx.gl != nil:
			ffi.GtkGlAreaQueueRender(v.fx.gl.area)
		case v.shader != nil:
			ffi.GtkGlAreaQueueRender(v.shader.area)
		default:
			v.canvas.whole = true
			w.redrawCanvas(v)
		}
	}
}

// maxCanvasImages bounds the unkept encoded sources a window's canvases keep, loaded or failed, and is exceeded only by loads under way, which are never evicted; the least recently drawn go first, but never one kept via keepCanvasImage or drawn by the frame under way, so a frame drawing more keeps them all until a later frame draws others.
const maxCanvasImages = 64

func (w *window) isCanvasImageKept(key string) bool { return w.canvasKept[key] > 0 }

func (w *window) canvasImageBytesLimit() int64 {
	if !w.canvasImageLimitSet {
		return driver.DefaultImageCacheLimit
	}
	return w.canvasImageLimit
}

func (w *window) setCanvasImageCacheLimit(maxBytes int64) {
	imageload.SetCacheLimit(maxBytes)
	pictures.setLimit(maxBytes)
	if maxBytes < 0 {
		maxBytes = 0
	}
	w.canvasImageLimit = maxBytes
	w.canvasImageLimitSet = true
	w.canvasPass = w.canvasImageUse
	w.evictCanvasImages(0)
	for _, v := range w.views {
		if v != nil && v.shader != nil {
			v.shader.trimTextures(w, true, maxBytes)
		}
		if v != nil && v.fx != nil && v.fx.gl != nil {
			v.fx.gl.trimTextures(w, true, maxBytes)
		}
	}
}

func (w *window) trimCanvasImages() {
	w.canvasPass = w.canvasImageUse
	for key, slot := range w.canvasImages {
		if w.canvasKept[key] == 0 && slot.load == nil {
			slot.reset(driver.ImageSource{})
			delete(w.canvasImages, key)
		}
	}
	for _, v := range w.views {
		if v != nil && v.shader != nil {
			v.shader.trimAllUnkeptTextures(w)
		}
		if v != nil && v.fx != nil && v.fx.gl != nil {
			v.fx.gl.trimAllUnkeptTextures(w)
		}
	}
}

func (w *window) keepCanvasImage(key string) {
	imageload.Keep(w, key)
	if w.canvasClosed || key == "" {
		return
	}
	if w.canvasKept == nil {
		w.canvasKept = map[string]int{}
	}
	w.canvasKept[key]++
}

func (w *window) releaseCanvasImage(key string) {
	imageload.Release(w, key)
	if w.canvasClosed || key == "" {
		return
	}
	n := w.canvasKept[key]
	if n <= 0 {
		return
	}
	if n == 1 {
		delete(w.canvasKept, key)
	} else {
		w.canvasKept[key] = n - 1
	}
	w.evictCanvasImages(0)
	for _, v := range w.views {
		if v != nil && v.shader != nil {
			v.shader.trimTextures(w, false, 0)
		}
		if v != nil && v.fx != nil && v.fx.gl != nil {
			v.fx.gl.trimTextures(w, false, 0)
		}
	}
}

func (w *window) unkeptCanvasImages() int {
	n, _ := w.unkeptCanvasStats()
	return n
}

func (w *window) unkeptCanvasStats() (count int, bytes int64) {
	for key, slot := range w.canvasImages {
		if w.canvasKept[key] == 0 {
			count++
			bytes += slot.bytes
		}
	}
	return count, bytes
}

func (w *window) evictCanvasImages(reserve int) {
	limit := w.canvasImageBytesLimit()
	unkept, unkeptBytes := w.unkeptCanvasStats()
	for unkept+reserve > maxCanvasImages || unkeptBytes > limit || (limit == 0 && unkept > 0) {
		var oldest string
		var at uint64 = math.MaxUint64
		for key, slot := range w.canvasImages {
			// A kept image stays out of eviction; a load under way stays too: cancelling it would leave what waits for it, a canvas or a shader that draws only when its images arrive, without the image until it draws again, and canvases drawn in frames of their own would then cancel each other's loads forever.
			if w.canvasKept[key] == 0 && slot.load == nil && slot.used < at {
				oldest, at = key, slot.used
			}
		}
		if at > w.canvasPass {
			// Every unkept image loaded was drawn by the frame under way, or none has loaded: evicting one would load it again at the next frame, forever.
			break
		}
		old := w.canvasImages[oldest]
		unkeptBytes -= old.bytes
		old.reset(driver.ImageSource{})
		delete(w.canvasImages, oldest)
		unkept--
	}
}

// endCanvasPass ends the frame that drew the images used so far: they may be evicted from now on.
func (w *window) endCanvasPass() {
	w.canvasPassPosted = false
	w.canvasLastPass, w.canvasPass = w.canvasPass, w.canvasImageUse
	w.trimCanvasFrames(0, 0)
}

func (w *window) closeCanvasImages() {
	w.canvasClosed = true
	imageload.ReleaseOwner(w)
	w.closeOffscreen()
	for _, s := range w.canvasFrames {
		s.reset(driver.ImageSource{})
	}
	w.canvasFrames = nil
	w.canvasFramePixels = 0
	for key, s := range w.canvasImages {
		s.reset(driver.ImageSource{})
		delete(w.canvasImages, key)
	}
	clear(w.canvasKept)
	clear(w.canvasWaiting)
}

// maxCanvasFrames and maxCanvasFramePixels bound the pictures a window keeps of the pixels its canvases draw, but for those the last two frames drew, by count and by their pixels together (8 Mi, four 1920x1080 frames): a stream's older versions are never drawn again. The bounds do not cap what the last two frames drew, so a window whose canvases draw more than they hold in a frame keeps two frames of its copies.
const (
	maxCanvasFrames      = 8
	maxCanvasFramePixels = 1 << 23
)

func pixelCount(p *image.RGBA) int { return p.Rect.Dx() * p.Rect.Dy() }

// canvasFrame returns the slot of src's pixels, made at once. The window keeps those the last two frames drew, and of older ones the latest few, by the core's copy, the most recently drawn last: a canvas that draws again at the same versions makes none anew however many it draws, and the rest go, as each version is a copy of its own.
func (w *window) canvasFrame(src driver.ImageSource) *imageSlot {
	for i, s := range w.canvasFrames {
		if s.src.Pixels == src.Pixels {
			s.used = w.canvasImageUse
			copy(w.canvasFrames[i:], w.canvasFrames[i+1:])
			w.canvasFrames[len(w.canvasFrames)-1] = s
			return s
		}
	}
	s := &imageSlot{used: w.canvasImageUse}
	s.showPixels(src)
	w.trimCanvasFrames(1, pixelCount(src.Pixels))
	w.canvasFramePixels += pixelCount(src.Pixels)
	w.canvasFrames = append(w.canvasFrames, s)
	return s
}

// trimCanvasFrames releases the least recently drawn frames until frames more of pixels more fit the bounds, keeping those the last two frames drew: releasing one would make it again at the next frame, every frame, for canvases that draw more than the bounds hold (#2743).
func (w *window) trimCanvasFrames(frames, pixels int) {
	for len(w.canvasFrames) > 0 && w.canvasFrames[0].used <= w.canvasLastPass &&
		(len(w.canvasFrames)+frames > maxCanvasFrames || w.canvasFramePixels+pixels > maxCanvasFramePixels) {
		w.canvasFramePixels -= pixelCount(w.canvasFrames[0].src.Pixels)
		w.canvasFrames[0].reset(driver.ImageSource{})
		w.canvasFrames = slices.Delete(w.canvasFrames, 0, 1)
	}
}

func appendView(vs []*view, v *view) []*view {
	if slices.Contains(vs, v) {
		return vs
	}
	return append(vs, v)
}

// setColorAlpha sets c as the source with alpha multiplied by k.
func setColorAlpha(cr uintptr, c driver.Color, k float64) {
	r, g, b, a := c.Components()
	ffi.CairoSetSourceRgba(cr, r, g, b, a*k)
}

func cairoTransform(cr uintptr, m *cairoMatrix) { ffi.CairoTransform(cr, unsafe.Pointer(m)) }

func cairoSetMatrix(cr uintptr, m *cairoMatrix) { ffi.CairoSetMatrix(cr, unsafe.Pointer(m)) }

func cairoGetMatrix(cr uintptr, m *cairoMatrix) { ffi.CairoGetMatrix(cr, unsafe.Pointer(m)) }

func cairoPatternSetMatrix(p uintptr, m *cairoMatrix) {
	ffi.CairoPatternSetMatrix(p, unsafe.Pointer(m))
}
