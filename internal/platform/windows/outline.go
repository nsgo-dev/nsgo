//go:build windows

package windows

import (
	"runtime"
	"unsafe"
)

// glyphOutlines turns a laid-out text's glyphs into path geometries, for canvases to stroke and to fill with geometric precision: DirectWrite draws the layout through outliner, an IDWriteTextRenderer of NSGo's, whose DrawGlyphRun asks each run's font face for its glyphs' outline.

var (
	iidDWriteTextRenderer = parseGUID("ef8a8135-5cc6-45fe-8825-c5a0724eb819")
	iidDWritePixelSnap    = parseGUID("eaf3a2da-ecf4-4d24-b644-b34f6842024b")
)

// outliner is the renderer DirectWrite draws a layout through.
type outliner struct {
	vtbl     *[10]uintptr
	layout   *comObject
	factory  *comObject
	baseline float32
	fill     bool
	runs     []*comObject
	color    bool
	// faces, when set, collects each run's font descent instead of its
	// outlines (runFontDescents).
	faces *[]runDescent
}

// runDescent is how far below the baseline the font a run of a layout's
// text units from start to end is drawn in reaches, in points.
type runDescent struct {
	start, end uint32
	descent    float32
}

// runFontDescents returns the descent of each run's font as DirectWrite
// draws layout, fallback fonts included, in drawing order.
func runFontDescents(layout *comObject) []runDescent {
	var faces []runDescent
	o := &outliner{vtbl: &outlinerVtbl, layout: layout, faces: &faces}
	layout.callF(layoutDraw, 0b1100, 0, uintptr(unsafe.Pointer(o)), f32(0), f32(0))
	runtime.KeepAlive(o)
	return faces
}

// fontFaceGetMetrics is IDWriteFontFace::GetMetrics.
const fontFaceGetMetrics = 8

// fontDescent returns the descent of run's font face at its size.
func fontDescent(run *glyphRun) float32 {
	var fm fontMetrics
	run.fontFace.call(fontFaceGetMetrics, uintptr(unsafe.Pointer(&fm)))
	if fm.designUnitsPerEm == 0 {
		return 0
	}
	return float32(fm.descent) / float32(fm.designUnitsPerEm) * run.emSize
}

// glyphRun is DWRITE_GLYPH_RUN.
type glyphRun struct {
	fontFace  *comObject
	emSize    float32
	count     uint32
	indices   uintptr
	advances  uintptr
	offsets   uintptr
	sideways  int32
	bidiLevel uint32
}

// glyphRunDescription is DWRITE_GLYPH_RUN_DESCRIPTION.
type glyphRunDescription struct {
	locale   uintptr
	text     uintptr
	length   uint32
	clusters uintptr
	position uint32
}

// glyphOutlines returns the outlines of layout's runs in the layout's space, on the line whose baseline is baseline below its top; the caller releases the geometries. For a fill it first asks each run whether it has color glyphs, such as COLR emoji, whose outlines are only their silhouettes, and once one has, it returns no outlines and true, as the caller fills the text by DirectWrite instead.
func glyphOutlines(factory, layout *comObject, baseline float32, fill bool) ([]*comObject, bool) {
	o := &outliner{vtbl: &outlinerVtbl, layout: layout, factory: factory, baseline: baseline, fill: fill}
	layout.callF(layoutDraw, 0b1100, 0, uintptr(unsafe.Pointer(o)), f32(0), f32(0))
	runtime.KeepAlive(o)
	return o.runs, o.color
}

func outlinerQueryInterface(o *outliner, iid *guid, out *unsafe.Pointer) uintptr {
	if *iid == iidUnknown || *iid == iidDWriteTextRenderer || *iid == iidDWritePixelSnap {
		*out = unsafe.Pointer(o)
		return sOK
	}
	*out = nil
	return eNoInterface
}

// The outliner lives as long as glyphOutlines, which outlasts the draw.
func outlinerAddRef(*outliner) uintptr  { return 1 }
func outlinerRelease(*outliner) uintptr { return 1 }

func outlinerSnapping(_ *outliner, _ uintptr, disabled *int32) uintptr {
	*disabled = 1
	return sOK
}

func outlinerTransform(_ *outliner, _ uintptr, m *matrix3x2) uintptr {
	*m = identity.d2d()
	return sOK
}

func outlinerPixelsPerDip(_ *outliner, _ uintptr, ppd *float32) uintptr {
	*ppd = 1
	return sOK
}

// glyphRun outlines a run, moved to its origin in the layout so one brush space serves every run. Callbacks cannot read the baseline origin, which DirectWrite passes as floats, so the run's x is where the layout places its first character and its y the line's baseline.
func (o *outliner) glyphRun(run *glyphRun, desc *glyphRunDescription) uintptr {
	if run == nil || run.count == 0 || run.fontFace == nil {
		return sOK
	}
	if o.faces != nil {
		if desc != nil {
			*o.faces = append(*o.faces, runDescent{desc.position, desc.position + desc.length, fontDescent(run)})
		}
		return sOK
	}
	if o.color {
		return sOK
	}
	if f2 := theDWriteFactory2(); o.fill && f2 != nil {
		var enum *comObject
		if !failed(f2.callF(dw2TranslateColorGlyphRun, 0b11, f32(0), f32(0), uintptr(unsafe.Pointer(run)),
			uintptr(unsafe.Pointer(desc)), 0, 0, 0, uintptr(unsafe.Pointer(&enum)))) && enum != nil {
			enum.release()
			o.color = true
			for _, r := range o.runs {
				r.release()
			}
			o.runs = nil
			return sOK
		}
	}
	var x, y float32
	var metrics hitTestMetrics
	if desc != nil {
		o.layout.call(layoutHitTestTextPosition, uintptr(desc.position), 0, uintptr(unsafe.Pointer(&x)),
			uintptr(unsafe.Pointer(&y)), uintptr(unsafe.Pointer(&metrics)))
	}
	var geometry, sink *comObject
	if failed(o.factory.call(d2dFactoryCreatePathGeometry, uintptr(unsafe.Pointer(&geometry)))) {
		return sOK
	}
	if failed(geometry.call(pathOpen, uintptr(unsafe.Pointer(&sink)))) {
		geometry.release()
		return sOK
	}
	run.fontFace.callF(fontFaceGlyphOutline, 0b1, f32(run.emSize), run.indices, run.advances, run.offsets,
		uintptr(run.count), uintptr(run.sideways), uintptr(run.bidiLevel&1), sink.ptr())
	sink.call(sinkClose)
	sink.release()
	defer geometry.release()
	at := translation(float64(x), float64(o.baseline)).d2d()
	var moved *comObject
	if !failed(o.factory.call(d2dFactoryCreateTransformedGeometry, geometry.ptr(), uintptr(unsafe.Pointer(&at)),
		uintptr(unsafe.Pointer(&moved)))) && moved != nil {
		o.runs = append(o.runs, moved)
	}
	return sOK
}
