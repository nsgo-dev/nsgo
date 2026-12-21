//go:build windows

package windows

import (
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

const maxOffscreenPixels = 1 << 24

// offscreenEntry is a cached GPU-resident Direct2D bitmap for an
// OffscreenCanvas keyed by (ID, Version, gfxGeneration).
type offscreenEntry struct {
	version    uint64
	generation uint64
	bitmap     *comObject
	scale      float32
	points     driver.Size
	// meshPixels is bitmap's BGRA pixels, read back the first time a mesh samples this version.
	meshPixels []byte
	// width and height are bitmap's size in pixels.
	width, height uint32
	// canvasTint is bitmap with its channels multiplied by canvasTintColor, for a tinted canvas draw.
	canvasTint      *comObject
	canvasTintColor driver.Color
}

func (e *offscreenEntry) release() {
	if e != nil {
		releaseAll(&e.bitmap, &e.canvasTint)
	}
}

// tinted returns the bitmap op draws: the entry's own, or one copy of it multiplied by op's tint, read back once through a CPU-readable bitmap.
func (e *offscreenEntry) tinted(p *painter, op *driver.DrawOp) *comObject {
	if !op.Tinted || op.Color == 0xffffffff {
		return e.bitmap
	}
	if e.canvasTint != nil && e.canvasTintColor == op.Color {
		return e.canvasTint
	}
	releaseAll(&e.canvasTint)
	w, h := e.width, e.height
	props := bitmapProperties1{format: dxgiFormatBGRA, alphaMode: d2dAlphaPremultiplied, dpiX: 96 * e.scale, dpiY: 96 * e.scale,
		options: d2dBitmapCPURead | d2dBitmapCannotDraw}
	var readable *comObject
	if failed(ffi.DCCreateBitmap(p.dc.ptr(), ffi.SizeU{Width: w, Height: h}, nil, 0, unsafe.Pointer(&props), unsafe.Pointer(&readable))) {
		return nil
	}
	defer readable.release()
	ffi.RTFlush(p.dc.ptr(), 0, 0)
	if failed(ffi.BitmapCopyFromBitmap(readable.ptr(), 0, e.bitmap.ptr(), nil)) {
		return nil
	}
	var mapped struct {
		pitch uint32
		bits  *byte
	}
	if failed(ffi.BitmapMap(readable.ptr(), d2dMapRead, unsafe.Pointer(&mapped))) {
		return nil
	}
	row := int(w) * 4
	pix := make([]byte, row*int(h))
	rows := unsafe.Slice(mapped.bits, int(mapped.pitch)*int(h))
	for y := range int(h) {
		at := y * int(mapped.pitch)
		driver.TintImagePixels(pix[y*row:(y+1)*row], rows[at:at+row], op.Color, true, true)
	}
	ffi.BitmapUnmap(readable.ptr())
	props.options = 0
	var bmp *comObject
	if failed(ffi.DCCreateBitmap(p.dc.ptr(), ffi.SizeU{Width: w, Height: h}, &pix[0], uintptr(row), unsafe.Pointer(&props), unsafe.Pointer(&bmp))) {
		return nil
	}
	e.canvasTint, e.canvasTintColor = bmp, op.Color
	return bmp
}

func (w *window) releaseOffscreen(id uint64) {
	if e := w.offscreen[id]; e != nil {
		e.release()
		delete(w.offscreen, id)
	}
}

func (w *window) closeOffscreen() {
	for id, e := range w.offscreen {
		e.release()
		delete(w.offscreen, id)
	}
	clear(w.offscreenRendering)
}

// offscreenBitmap returns the cached GPU Direct2D bitmap for off, rendering
// off.Drawing into a bitmap render target only on first use, after a version
// change, or after a graphics device reset.
func (p *painter) offscreenBitmap(v *view, off *driver.OffscreenCanvas) *offscreenEntry {
	if p.resolveOffscreen != nil {
		return p.resolveOffscreen(off)
	}
	w := p.w
	if w == nil || w.canvasClosed || off == nil {
		return nil
	}
	if e := w.offscreen[off.ID]; e != nil && e.version == off.Version && e.generation == gfxGeneration && e.bitmap != nil {
		return e
	}
	if w.offscreenRendering[off.ID] {
		return nil
	}
	pw, ph := off.PixelSize()
	if pw <= 0 || ph <= 0 || pw*ph > maxOffscreenPixels {
		return nil
	}
	scale := off.EffectiveScale()
	props := bitmapProperties1{
		format:    dxgiFormatBGRA,
		alphaMode: d2dAlphaPremultiplied,
		dpiX:      96 * scale,
		dpiY:      96 * scale,
		options:   d2dBitmapTarget,
	}
	var bmp *comObject
	if failed(ffi.DCCreateBitmap(p.dc.ptr(), ffi.SizeU{Width: uint32(pw), Height: uint32(ph)}, nil, 0, unsafe.Pointer(&props), unsafe.Pointer(&bmp))) {
		return nil
	}
	if w.offscreenRendering == nil {
		w.offscreenRendering = map[uint64]bool{}
	}
	w.offscreenRendering[off.ID] = true
	defer delete(w.offscreenRendering, off.ID)

	waited := false
	var dc *comObject
	if failed(ffi.D2DDeviceCreateDeviceContext(p.g.device.ptr(), 0, unsafe.Pointer(&dc))) {
		bmp.release()
		return nil
	}
	defer dc.release()
	ffi.DCSetTarget(dc.ptr(), bmp.ptr())
	ffi.RTSetDpi(dc.ptr(), 96*scale, 96*scale)
	ffi.RTBeginDraw(dc.ptr())
	op := &painter{w: p.w, g: p.g, dc: dc, scale: scale, m: identity, alpha: 1, brush: p.brush}
	op.setTransform(identity)
	clearCol := colorF{}
	ffi.RTClear(dc.ptr(), unsafe.Pointer(&clearCol))
	c := op.newCanvasPlayer(v, off.Drawing, identity, float32(off.Size.Width), float32(off.Size.Height))
	c.off = bmp
	if off.Drawing != nil {
		c.playAll(off.Drawing.Ops)
	}
	waited = c.waited
	for len(op.pushed) > 0 {
		op.pop()
	}
	hr := ffi.RTEndDraw(dc.ptr(), 0, 0)
	ffi.DCSetTarget(dc.ptr(), 0)
	if failed(hr) {
		bmp.release()
		return nil
	}

	if w.offscreen == nil {
		w.offscreen = map[uint64]*offscreenEntry{}
	}
	if old := w.offscreen[off.ID]; old != nil {
		old.release()
	}
	version := off.Version
	if waited {
		// Keep the bitmap alive through this frame, but re-render on the next
		// pass once async images inside the offscreen drawing have loaded.
		version = 0
	}
	e := &offscreenEntry{
		version:    version,
		generation: gfxGeneration,
		bitmap:     bmp,
		scale:      scale,
		points:     off.Size,
		width:      uint32(pw),
		height:     uint32(ph),
	}
	w.offscreen[off.ID] = e
	return e
}

// drawOffscreenImage draws an Image view whose source is an OffscreenCanvas.
func (p *painter) drawOffscreenImage(v *view, s *imageSlot, r rectF) {
	e := p.offscreenBitmap(v, s.src.Offscreen)
	if e == nil || e.bitmap == nil {
		return
	}
	nat := e.points
	if s.src.Size.Width > 0 && s.src.Size.Height > 0 {
		nat = s.src.Size
	}
	box := driver.Size{Width: driver.Points(r.right - r.left), Height: driver.Points(r.bottom - r.top)}
	fitted := v.imageConfig().ResizeMode.Fit(nat, box, v.imageConfig().Position)
	d := rectF{
		left:   r.left + float32(fitted.Origin.X),
		top:    r.top + float32(fitted.Origin.Y),
		right:  r.left + float32(fitted.Origin.X+fitted.Size.Width),
		bottom: r.top + float32(fitted.Origin.Y+fitted.Size.Height),
	}
	if d.empty() {
		return
	}
	src := rectF{0, 0, float32(e.points.Width), float32(e.points.Height)}
	ffi.RTDrawBitmap(p.dc.ptr(), e.bitmap.ptr(), unsafe.Pointer(&d), 1, imageInterpolation(v.imageConfig().Sampling), unsafe.Pointer(&src))
}
